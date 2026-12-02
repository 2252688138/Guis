// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package grpcx

import (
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

// UnaryHandler 一元处理器：收到请求字节，返回响应字节或错误（错误会转成状态码）。
type UnaryHandler func(ctx context.Context, req []byte, md Metadata) ([]byte, error)

// StreamHandler 流式处理器：通过 ServerStream 收发消息。
type StreamHandler func(st *ServerStream) error

// UnaryInterceptor 一元调用拦截器：可做鉴权、日志、限流。
type UnaryInterceptor func(ctx context.Context, method string, req []byte, md Metadata, next UnaryHandler) ([]byte, error)

// Server gRPC 服务端，并发安全。用 NewServer 构造后注册方法，再 Serve / ListenAndServe。
type Server struct {
	mu       sync.RWMutex
	unary    map[string]UnaryHandler
	stream   map[string]StreamHandler
	codec    Codec
	max      int
	tlsCfg   *tls.Config
	filters  []UnaryInterceptor
	httpSrv  *http.Server
	serveMu  sync.Mutex
	shutdown bool
}

// ServerOption 服务端选项。
type ServerOption func(*Server)

// WithServerCodec 指定服务端默认编解码器（默认 JSONCodec）。
func WithServerCodec(c Codec) ServerOption {
	return func(s *Server) {
		if c != nil {
			s.codec = c
		}
	}
}

// WithServerMaxMessageSize 指定服务端单条消息上限（默认 MaxMessageSize）。
func WithServerMaxMessageSize(n int) ServerOption {
	return func(s *Server) {
		if n > 0 {
			s.max = n
		}
	}
}

// WithServerTLS 指定服务端 TLS 配置（证书可在此设置，也可用 ServeTLS 传文件）。
func WithServerTLS(cfg *tls.Config) ServerOption {
	return func(s *Server) { s.tlsCfg = cfg }
}

// WithUnaryInterceptor 追加一元调用拦截器（按追加顺序执行，先加的最外层）。
func WithUnaryInterceptor(fn UnaryInterceptor) ServerOption {
	return func(s *Server) {
		if fn != nil {
			s.filters = append(s.filters, fn)
		}
	}
}

// NewServer 创建服务端。
func NewServer(opts ...ServerOption) *Server {
	s := &Server{
		unary:  map[string]UnaryHandler{},
		stream: map[string]StreamHandler{},
		codec:  DefaultCodec,
		max:    MaxMessageSize,
	}
	for _, o := range opts {
		o(s)
	}
	if s.codec == nil {
		s.codec = DefaultCodec
	}
	return s
}

// RegisterUnary 注册一元方法（method 形如 "/package.Service/Method"，缺前导斜杠会自动补）。
func (s *Server) RegisterUnary(method string, h UnaryHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unary[normalizeMethod(method)] = h
}

// RegisterStream 注册流式方法（客户端流 / 服务端流 / 双向流共用）。
func (s *Server) RegisterStream(method string, h StreamHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stream[normalizeMethod(method)] = h
}

// RegisterUnary 是泛型便利注册函数：自动完成编解码，业务只面对结构体。
func RegisterUnary[Req, Resp any](s *Server, method string, fn func(ctx context.Context, req *Req) (*Resp, error)) {
	s.RegisterUnary(method, func(ctx context.Context, raw []byte, md Metadata) ([]byte, error) {
		var req Req
		if len(raw) > 0 {
			if err := s.codec.Unmarshal(raw, &req); err != nil {
				return nil, Wrap(InvalidArgument, fmt.Errorf("grpcx: 解码请求失败: %w", err))
			}
		}
		resp, err := fn(ctx, &req)
		if err != nil {
			return nil, err
		}
		if resp == nil {
			return nil, nil
		}
		return s.codec.Marshal(resp)
	})
}

// Codec 返回服务端编解码器。
func (s *Server) Codec() Codec { return s.codec }

// Handler 返回可挂到已有 http.Server 的处理器（需要该服务器支持 HTTP/2）。
func (s *Server) Handler() http.Handler { return s }

// ServeHTTP 实现 http.Handler（gRPC 请求入口）。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "grpcx: 只接受 POST", http.StatusMethodNotAllowed)
		return
	}
	method := normalizeMethod(r.URL.Path)
	s.mu.RLock()
	uh, isUnary := s.unary[method]
	sh, isStream := s.stream[method]
	s.mu.RUnlock()
	if !isUnary && !isStream {
		s.writeStatusOnly(w, New(Unimplemented, "grpcx: 未注册的方法 "+method))
		return
	}

	ctx := r.Context()
	if v := r.Header.Get("Grpc-Timeout"); v != "" {
		if ns, ok := decodeTimeout(v); ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, time.Duration(ns))
			defer cancel()
		}
	}
	md := metadataFromHeader(r.Header)

	ct := r.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "application/grpc") {
		ct = "application/grpc+" + s.codec.Name()
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)

	if isUnary {
		payload, err := decodeMessage(r.Body, s.max)
		if err != nil && !errors.Is(err, io.EOF) {
			writeTrailerStatus(w, decodeError(err))
			return
		}
		if len(s.filters) > 0 {
			uh = s.chain(method, uh)
		}
		out, herr := uh(ctx, payload, md)
		if herr != nil {
			writeTrailerStatus(w, FromError(herr))
			return
		}
		frame, ferr := encodeMessage(out)
		if ferr != nil {
			writeTrailerStatus(w, Wrap(ResourceExhausted, ferr))
			return
		}
		if _, werr := w.Write(frame); werr != nil {
			return
		}
		if flusher != nil {
			flusher.Flush()
		}
		writeTrailerStatus(w, nil)
		return
	}

	st := &ServerStream{
		ctx:     ctx,
		method:  method,
		md:      md,
		codec:   s.codec,
		r:       r.Body,
		w:       w,
		flusher: flusher,
		max:     s.max,
	}
	if err := sh(st); err != nil {
		st.SetStatus(FromError(err))
	}
	st.writeTrailers()
}

// chain 把拦截器串成调用链。
func (s *Server) chain(method string, h UnaryHandler) UnaryHandler {
	next := h
	for i := len(s.filters) - 1; i >= 0; i-- {
		fn := s.filters[i]
		inner := next
		next = func(ctx context.Context, req []byte, md Metadata) ([]byte, error) {
			return fn(ctx, method, req, md, func(c context.Context, r []byte, m Metadata) ([]byte, error) {
				return inner(c, r, m)
			})
		}
	}
	return next
}

// writeStatusOnly 在不处理消息体的情况下直接返回状态（方法未注册等）。
func (s *Server) writeStatusOnly(w http.ResponseWriter, st *Status) {
	w.Header().Set("Content-Type", "application/grpc+"+s.codec.Name())
	w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
	w.WriteHeader(http.StatusOK)
	writeTrailerStatus(w, st)
}

// writeTrailerStatus 写出 grpc-status / grpc-message trailer（nil 表示 OK）。
func writeTrailerStatus(w http.ResponseWriter, st *Status) {
	code := OK
	msg := ""
	if st != nil {
		code, msg = st.Code, st.Message
	}
	w.Header().Set(http.TrailerPrefix+"Grpc-Status", strconv.Itoa(int(code)))
	if msg != "" {
		w.Header().Set(http.TrailerPrefix+"Grpc-Message", encodeGrpcMessage(msg))
	}
}

// ServerStream 服务端视角的一条流：RecvMsg 读客户端消息，SendMsg 写响应消息。
type ServerStream struct {
	ctx     context.Context
	method  string
	md      Metadata
	codec   Codec
	r       io.Reader
	w       http.ResponseWriter
	flusher http.Flusher
	max     int

	mu       sync.Mutex
	trailer  Metadata
	status   *Status
	sentHead bool
	wrote    bool
	recvDone bool
}

// Context 返回流上下文（含 grpc-timeout 派生的 deadline）。
func (s *ServerStream) Context() context.Context { return s.ctx }

// Method 返回方法全名。
func (s *ServerStream) Method() string { return s.method }

// Metadata 返回客户端带来的 metadata。
func (s *ServerStream) Metadata() Metadata { return s.md.Clone() }

// RecvMsg 读取一条客户端消息；客户端流结束时返回 io.EOF。
func (s *ServerStream) RecvMsg(v any) error {
	s.mu.Lock()
	if s.recvDone {
		s.mu.Unlock()
		return io.EOF
	}
	s.mu.Unlock()
	msg, err := decodeMessage(s.r, s.max)
	if err != nil {
		if errors.Is(err, io.EOF) {
			s.mu.Lock()
			s.recvDone = true
			s.mu.Unlock()
			return io.EOF
		}
		return decodeError(err)
	}
	if v == nil {
		return nil
	}
	if err := s.codec.Unmarshal(msg, v); err != nil {
		return Wrap(InvalidArgument, fmt.Errorf("grpcx: 解码请求失败: %w", err))
	}
	return nil
}

// SendMsg 发送一条响应消息（首次发送会触发响应头发出）。
func (s *ServerStream) SendMsg(v any) error {
	payload, err := s.codec.Marshal(v)
	if err != nil {
		return Wrap(Internal, fmt.Errorf("grpcx: 编码响应失败: %w", err))
	}
	frame, err := encodeMessage(payload)
	if err != nil {
		return Wrap(ResourceExhausted, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, werr := s.w.Write(frame); werr != nil {
		return Wrap(Unavailable, werr)
	}
	s.wrote = true
	if s.flusher != nil {
		s.flusher.Flush()
	}
	return nil
}

// SendHeader 立即发出响应头并附加 metadata（重复调用只有第一次生效）。
func (s *ServerStream) SendHeader(md Metadata) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sentHead {
		return nil
	}
	md.applyToHeader(s.w.Header())
	if s.flusher != nil {
		s.flusher.Flush()
	}
	s.sentHead = true
	return nil
}

// SetTrailer 设置流结束时附带的 trailer metadata。
func (s *ServerStream) SetTrailer(md Metadata) {
	if md == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.trailer == nil {
		s.trailer = Metadata{}
	}
	for k, vs := range md {
		for _, v := range vs {
			s.trailer.Add(k, v)
		}
	}
}

// SetStatus 设置流的结束状态（nil 表示 OK）。已设置过非 OK 状态时不覆盖。
func (s *ServerStream) SetStatus(st *Status) {
	if st == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != nil && s.status.Code != OK {
		return
	}
	s.status = st
}

// Flush 把已写出的消息推给客户端（长连接推送时用）。
func (s *ServerStream) Flush() error {
	if s.flusher != nil {
		s.flusher.Flush()
	}
	return nil
}

// writeTrailers 由 ServeHTTP 在 handler 返回后调用，写出状态码与自定义 trailer。
func (s *ServerStream) writeTrailers() {
	s.mu.Lock()
	md := s.trailer
	st := s.status
	s.mu.Unlock()
	writeTrailerStatus(s.w, st)
	if len(md) > 0 {
		md.writeToTrailer(s.w.Header())
	}
}

// Serve 在已就绪的监听器上提供服务；未配置 TLS 时走明文 h2c（prior knowledge）。
func (s *Server) Serve(ln net.Listener) error {
	srv, err := s.buildServer(false)
	if err != nil {
		return err
	}
	s.serveMu.Lock()
	s.httpSrv = srv
	s.serveMu.Unlock()
	return srv.Serve(ln)
}

// ListenAndServe 监听 addr 并提供明文 h2c 服务。
func (s *Server) ListenAndServe(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return s.Serve(ln)
}

// ServeTLS 在已就绪的监听器上提供 TLS 服务（证书来自文件）。
func (s *Server) ServeTLS(ln net.Listener, certFile, keyFile string) error {
	srv, err := s.buildServer(true)
	if err != nil {
		return err
	}
	s.serveMu.Lock()
	s.httpSrv = srv
	s.serveMu.Unlock()
	return srv.ServeTLS(ln, certFile, keyFile)
}

// ListenAndServeTLS 监听 addr 并提供 TLS 服务。
func (s *Server) ListenAndServeTLS(addr, certFile, keyFile string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return s.ServeTLS(ln, certFile, keyFile)
}

// Addr 返回当前监听地址（Serve 启动后可用，未启动返回空串）。
func (s *Server) Addr() string {
	s.serveMu.Lock()
	defer s.serveMu.Unlock()
	if s.httpSrv == nil {
		return ""
	}
	addrs := s.httpSrv.Addr
	return addrs
}

// Shutdown 优雅关闭服务（等待进行中的请求结束）。
func (s *Server) Shutdown(ctx context.Context) error {
	s.serveMu.Lock()
	srv := s.httpSrv
	s.shutdown = true
	s.serveMu.Unlock()
	if srv == nil {
		return nil
	}
	return srv.Shutdown(ctx)
}

// buildServer 构造底层 http.Server，按 tls 与否选择 HTTP/2 形态。
func (s *Server) buildServer(useTLS bool) (*http.Server, error) {
	var protos http.Protocols
	if useTLS || s.tlsCfg != nil {
		protos.SetHTTP2(true)
	} else {
		protos.SetUnencryptedHTTP2(true)
	}
	srv := &http.Server{
		Handler:   s,
		Protocols: &protos,
		TLSConfig: s.tlsCfg,
	}
	if useTLS {
		if srv.TLSConfig == nil {
			srv.TLSConfig = &tls.Config{}
		}
		srv.TLSConfig.NextProtos = []string{"h2"}
	}
	return srv, nil
}
