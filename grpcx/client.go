// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package grpcx

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// dialConfig Dial 的可选参数集合。
type dialConfig struct {
	codec   Codec
	max     int
	timeout time.Duration
	tlsCfg  *tls.Config
	headers Metadata
}

// DialOption 客户端拨号选项。
type DialOption func(*dialConfig)

// WithCodec 指定编解码器（默认 JSONCodec）。
func WithCodec(c Codec) DialOption {
	return func(cfg *dialConfig) {
		if c != nil {
			cfg.codec = c
		}
	}
}

// WithMaxMessageSize 指定单条消息上限（默认 MaxMessageSize）。
func WithMaxMessageSize(n int) DialOption {
	return func(cfg *dialConfig) {
		if n > 0 {
			cfg.max = n
		}
	}
}

// WithDialTimeout 指定建连 / TLS 握手超时（默认 10s，不影响单次调用时长）。
func WithDialTimeout(d time.Duration) DialOption {
	return func(cfg *dialConfig) {
		if d > 0 {
			cfg.timeout = d
		}
	}
}

// WithTLS 启用 TLS（不传参数则用系统默认校验；服务端自签证书请自行构造 tls.Config）。
// 不调用本选项时客户端走明文 h2c。
func WithTLS(tlsCfg ...*tls.Config) DialOption {
	return func(cfg *dialConfig) {
		if len(tlsCfg) > 0 && tlsCfg[0] != nil {
			cfg.tlsCfg = tlsCfg[0]
		} else {
			cfg.tlsCfg = &tls.Config{}
		}
	}
}

// WithInsecureSkipVerify 启用 TLS 并跳过证书校验（仅调试 / 自签环境用）。
func WithInsecureSkipVerify() DialOption {
	return func(cfg *dialConfig) {
		cfg.tlsCfg = &tls.Config{InsecureSkipVerify: true}
	}
}

// WithDefaultMetadata 设置每次调用都会带上的 metadata。
func WithDefaultMetadata(md Metadata) DialOption {
	return func(cfg *dialConfig) {
		if md != nil {
			cfg.headers = md.Clone()
		}
	}
}

// Client gRPC 客户端，并发安全；用完请 Close。
type Client struct {
	baseURL string // scheme://host:port
	hc      *http.Client
	codec   Codec
	max     int
	headers Metadata

	mu     sync.RWMutex
	closed bool
}

// Dial 连接 gRPC 服务端。target 形如 "127.0.0.1:50051"，也可带 "http://" 前缀；
// 传 WithTLS 时走 TLS（"https://" 前缀等价）。
func Dial(target string, opts ...DialOption) (*Client, error) {
	cfg := dialConfig{codec: DefaultCodec, max: MaxMessageSize, timeout: 10 * time.Second}
	for _, o := range opts {
		o(&cfg)
	}
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, errors.New("grpcx: 连接地址不能为空")
	}

	scheme := "http"
	switch {
	case strings.HasPrefix(target, "https://"):
		scheme, target = "https", strings.TrimPrefix(target, "https://")
		if cfg.tlsCfg == nil {
			cfg.tlsCfg = &tls.Config{}
		}
	case strings.HasPrefix(target, "http://"):
		scheme, target = "http", strings.TrimPrefix(target, "http://")
	case cfg.tlsCfg != nil:
		scheme = "https"
	}
	target = strings.TrimSuffix(target, "/")

	var protos http.Protocols
	if scheme == "https" {
		protos.SetHTTP2(true)
	} else {
		protos.SetUnencryptedHTTP2(true)
	}
	tr := &http.Transport{
		Protocols:           &protos,
		TLSClientConfig:     cfg.tlsCfg,
		DialContext:         (&net.Dialer{Timeout: cfg.timeout, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout: cfg.timeout,
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 32,
		IdleConnTimeout:     90 * time.Second,
		ForceAttemptHTTP2:   true,
		// gRPC 自带消息级语义，传输层不要再加压缩与自动重试。
		DisableCompression: true,
	}
	return &Client{
		baseURL: scheme + "://" + target,
		hc:      &http.Client{Transport: tr},
		codec:   cfg.codec,
		max:     cfg.max,
		headers: cfg.headers,
	}, nil
}

// Codec 返回当前编解码器。
func (c *Client) Codec() Codec { return c.codec }

// Target 返回客户端连接的目标（scheme://host:port）。
func (c *Client) Target() string { return c.baseURL }

// Invoke 发起一次 Unary 调用。in 为请求消息（可为 nil），out 为响应落点（可为 nil，
// 表示只关心状态）。method 形如 "/package.Service/Method"。
func (c *Client) Invoke(ctx context.Context, method string, in, out any, opts ...CallOption) error {
	cc := callConfig{}
	for _, o := range opts {
		o(&cc)
	}
	if cc.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cc.timeout)
		defer cancel()
	}
	if ctx == nil {
		ctx = context.Background()
	}

	payload, err := c.codec.Marshal(in)
	if err != nil {
		return Wrap(Internal, fmt.Errorf("grpcx: 编码请求失败: %w", err))
	}
	frame, err := encodeMessage(payload)
	if err != nil {
		return Wrap(ResourceExhausted, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+normalizeMethod(method), bytes.NewReader(frame))
	if err != nil {
		return Wrap(Internal, err)
	}
	c.applyHeaders(req, cc)
	resp, err := c.hc.Do(req)
	if err != nil {
		return wrapCallError(ctx, err)
	}
	defer resp.Body.Close()

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, int64(c.max)+frameHeaderSize))
	if resp.StatusCode != http.StatusOK {
		return httpStatusToStatus(resp, raw)
	}
	if st, has := trailerStatus(resp); has && st != nil {
		return st
	}
	if readErr != nil {
		return wrapCallError(ctx, readErr)
	}
	if len(raw) == 0 {
		if out == nil {
			return nil
		}
		return Wrap(Internal, ErrNoMessage)
	}
	msg, err := decodeMessage(bytes.NewReader(raw), c.max)
	if err != nil {
		return decodeError(err)
	}
	if out == nil {
		return nil
	}
	if err := c.codec.Unmarshal(msg, out); err != nil {
		return Wrap(Internal, fmt.Errorf("grpcx: 解码响应失败: %w", err))
	}
	return nil
}

// Invoke 是泛型便利函数：一次调用完成编解码。
func Invoke[Req, Resp any](ctx context.Context, c *Client, method string, req *Req, opts ...CallOption) (*Resp, error) {
	var out Resp
	if err := c.Invoke(ctx, method, req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// NewStream 打开一条双向流（客户端流 / 服务端流 / 双向流都用它）。
// 调用方负责 Close；只做服务端流时记得先 CloseSend。
func (c *Client) NewStream(ctx context.Context, method string, opts ...CallOption) (*Stream, error) {
	cc := callConfig{}
	for _, o := range opts {
		o(&cc)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var cancel context.CancelFunc
	if cc.timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, cc.timeout)
	}

	pr, pw := io.Pipe()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+normalizeMethod(method), pr)
	if err != nil {
		if cancel != nil {
			cancel()
		}
		return nil, Wrap(Internal, err)
	}
	c.applyHeaders(req, cc)

	s := &Stream{
		ctx:    ctx,
		cancel: cancel,
		codec:  c.codec,
		max:    c.max,
		pw:     pw,
		ready:  make(chan struct{}),
	}
	go func() {
		resp, err := c.hc.Do(req)
		s.setResponse(resp, err)
		if err != nil {
			_ = pr.CloseWithError(err)
		}
	}()
	return s, nil
}

// applyHeaders 统一设置 gRPC 请求头 + metadata + 超时。
func (c *Client) applyHeaders(req *http.Request, cc callConfig) {
	req.Header.Set("Content-Type", "application/grpc+"+c.codec.Name())
	req.Header.Set("Te", "trailers")
	req.Header.Set("User-Agent", "grpcx/1.0 (guis)")
	if len(c.headers) > 0 {
		c.headers.applyToHeader(req.Header)
	}
	if len(cc.headers) > 0 {
		cc.headers.applyToHeader(req.Header)
	}
	if dl, ok := req.Context().Deadline(); ok {
		req.Header.Set("Grpc-Timeout", encodeTimeout(time.Until(dl).Nanoseconds()))
	}
}

// Close 关闭客户端（关闭底层空闲连接）。
func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	if tr, ok := c.hc.Transport.(*http.Transport); ok {
		tr.CloseIdleConnections()
	}
	return nil
}

// callConfig 单次调用的可选参数。
type callConfig struct {
	headers Metadata
	timeout time.Duration
}

// CallOption 单次调用选项。
type CallOption func(*callConfig)

// WithCallMetadata 为本次调用追加 metadata（同键累加）。
func WithCallMetadata(md Metadata) CallOption {
	return func(cc *callConfig) {
		if md == nil {
			return
		}
		if cc.headers == nil {
			cc.headers = Metadata{}
		}
		for k, vs := range md {
			for _, v := range vs {
				cc.headers.Add(k, v)
			}
		}
	}
}

// WithCallHeader 为本次调用追加一个 metadata 键值。
func WithCallHeader(k, v string) CallOption {
	return WithCallMetadata(NewMetadata(k, v))
}

// WithCallTimeout 为本次调用设置超时（写入 grpc-timeout，同时约束本地等待）。
func WithCallTimeout(d time.Duration) CallOption {
	return func(cc *callConfig) {
		if d > 0 {
			cc.timeout = d
		}
	}
}

// Stream 一条 gRPC 流：SendMsg 发请求消息，RecvMsg 收响应消息，
// RecvMsg 返回 io.EOF 表示流正常结束（状态码非 OK 时返回 *Status）。
type Stream struct {
	ctx    context.Context
	cancel context.CancelFunc
	codec  Codec
	max    int
	pw     *io.PipeWriter

	ready    chan struct{}
	resp     *http.Response
	doErr    error
	header   Metadata
	trailer  Metadata
	recvDone bool
	sendDone bool
	mu       sync.Mutex
}

func (s *Stream) setResponse(resp *http.Response, err error) {
	s.mu.Lock()
	s.resp, s.doErr = resp, err
	if resp != nil {
		s.header = metadataFromHeader(resp.Header)
	}
	s.mu.Unlock()
	close(s.ready)
}

// Context 返回流的上下文。
func (s *Stream) Context() context.Context { return s.ctx }

// SendMsg 发送一条请求消息。
func (s *Stream) SendMsg(v any) error {
	s.mu.Lock()
	done := s.sendDone
	s.mu.Unlock()
	if done {
		return errors.New("grpcx: 流已关闭发送方向")
	}
	payload, err := s.codec.Marshal(v)
	if err != nil {
		return Wrap(Internal, fmt.Errorf("grpcx: 编码请求失败: %w", err))
	}
	frame, err := encodeMessage(payload)
	if err != nil {
		return Wrap(ResourceExhausted, err)
	}
	if _, err := s.pw.Write(frame); err != nil {
		return wrapCallError(s.ctx, err)
	}
	return nil
}

// CloseSend 关闭发送方向（服务端据此判断客户端流结束）。
func (s *Stream) CloseSend() error {
	s.mu.Lock()
	if s.sendDone {
		s.mu.Unlock()
		return nil
	}
	s.sendDone = true
	s.mu.Unlock()
	return s.pw.Close()
}

// Header 返回响应头 metadata（阻塞到收到响应头为止）。
func (s *Stream) Header() (Metadata, error) {
	<-s.ready
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.doErr != nil {
		return nil, wrapCallError(s.ctx, s.doErr)
	}
	if s.resp.StatusCode != http.StatusOK {
		return nil, httpStatusToStatus(s.resp, nil)
	}
	return s.header.Clone(), nil
}

// Trailer 返回响应 trailer metadata（需等流读完后才完整）。
func (s *Stream) Trailer() Metadata {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resp == nil {
		return Metadata{}
	}
	return metadataFromHeader(s.resp.Trailer)
}

// RecvMsg 接收一条响应消息；流正常结束返回 io.EOF，
// 服务端返回非 OK 状态时返回 *Status。
func (s *Stream) RecvMsg(v any) error {
	<-s.ready
	s.mu.Lock()
	resp, doErr := s.resp, s.doErr
	s.mu.Unlock()
	if doErr != nil {
		return wrapCallError(s.ctx, doErr)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return httpStatusToStatus(resp, body)
	}
	msg, err := decodeMessage(resp.Body, s.max)
	if err != nil {
		if errors.Is(err, io.EOF) {
			s.mu.Lock()
			s.recvDone = true
			s.mu.Unlock()
			if st, has := trailerStatus(resp); has && st != nil {
				return st
			}
			return io.EOF
		}
		return decodeError(err)
	}
	if v == nil {
		return nil
	}
	if err := s.codec.Unmarshal(msg, v); err != nil {
		return Wrap(Internal, fmt.Errorf("grpcx: 解码响应失败: %w", err))
	}
	return nil
}

// Close 关闭流（中途取消时调用；正常结束也建议 defer）。
func (s *Stream) Close() error {
	if s == nil {
		return nil
	}
	_ = s.pw.Close()
	s.mu.Lock()
	resp := s.resp
	s.mu.Unlock()
	if resp != nil {
		_ = resp.Body.Close()
	}
	if s.cancel != nil {
		s.cancel()
	}
	return nil
}

// normalizeMethod 保证方法名以 "/" 开头。
func normalizeMethod(method string) string {
	method = strings.TrimSpace(method)
	if method == "" {
		return "/"
	}
	if !strings.HasPrefix(method, "/") {
		return "/" + method
	}
	return method
}

// trailerStatus 读取 grpc-status trailer；has=false 表示对端没给（如纯 HTTP 对端）。
func trailerStatus(resp *http.Response) (*Status, bool) {
	gs := strings.TrimSpace(resp.Trailer.Get("Grpc-Status"))
	if gs == "" {
		return nil, false
	}
	n, err := strconv.Atoi(gs)
	if err != nil {
		return New(Internal, "grpcx: grpc-status 非法: "+gs), true
	}
	if Code(n) == OK {
		return nil, true
	}
	return New(Code(n), decodeGrpcMessage(resp.Trailer.Get("Grpc-Message"))), true
}

// httpStatusToStatus 把非 200 的 HTTP 响应映射成 gRPC 状态（遵循 gRPC 规范的映射表）。
func httpStatusToStatus(resp *http.Response, body []byte) *Status {
	msg := ""
	if resp != nil && resp.Trailer != nil {
		msg = decodeGrpcMessage(resp.Trailer.Get("Grpc-Message"))
	}
	if msg == "" && len(body) > 0 {
		msg = strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
	}
	var code Code
	switch resp.StatusCode {
	case http.StatusBadRequest:
		code = Internal
	case http.StatusUnauthorized:
		code = Unauthenticated
	case http.StatusForbidden:
		code = PermissionDenied
	case http.StatusNotFound:
		code = Unimplemented
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		code = Unavailable
	default:
		code = Unknown
	}
	if msg == "" {
		msg = fmt.Sprintf("grpcx: 服务端返回 HTTP %d", resp.StatusCode)
	}
	return New(code, msg)
}

// decodeError 把帧解码错误映射成状态码。
func decodeError(err error) *Status {
	switch {
	case errors.Is(err, ErrMessageTooLarge):
		return Wrap(ResourceExhausted, err)
	case errors.Is(err, ErrCompressed):
		return Wrap(Unimplemented, err)
	}
	return Wrap(Internal, err)
}

// wrapCallError 把传输层 / ctx 错误映射成状态码。
func wrapCallError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx != nil {
		switch ctx.Err() {
		case context.Canceled:
			return Wrap(Canceled, err)
		case context.DeadlineExceeded:
			return Wrap(DeadlineExceeded, err)
		}
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return Wrap(DeadlineExceeded, err)
	}
	return Wrap(Unavailable, err)
}
