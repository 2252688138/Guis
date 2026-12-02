// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package netx

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

const (
	// MaxFrameSize 单条消息上限（默认 4 MiB）：防止对端用一个超大长度字段把本端内存拉爆。
	MaxFrameSize = 4 << 20
	// DefaultDialTimeout 拨号默认超时。
	DefaultDialTimeout = 10 * time.Second
)

var (
	// ErrFrameTooLarge 帧长度超过上限。
	ErrFrameTooLarge = errors.New("netx: 帧超过大小上限")
	// ErrClosed 连接已关闭。
	ErrClosed = errors.New("netx: 连接已关闭")
	// ErrConnNil 底层连接为空。
	ErrConnNil = errors.New("netx: 底层连接为空")
)

// TCPConn 是长度前缀分帧的 TCP 连接：每帧 = 4 字节大端长度 + 消息体。
// Send 可并发调用（内部加锁），Recv 只允许单协程调用。用 DialTCP、ListenTCP 的
// Accept 或 NewTCPConn 构造。
type TCPConn struct {
	c    net.Conn
	max  int
	wmu  sync.Mutex // 串行化写入，避免两帧字节交错
	mu   sync.Mutex // 保护 closed
	dead bool
}

// NewTCPConn 把已有 net.Conn 包装成分帧连接（帧上限 MaxFrameSize）。
func NewTCPConn(c net.Conn) *TCPConn {
	return &TCPConn{c: c, max: MaxFrameSize}
}

// SetMaxFrameSize 调整单条消息上限（n<=0 或超过 MaxFrameSize 时忽略）。
func (t *TCPConn) SetMaxFrameSize(n int) {
	if n > 0 && n <= MaxFrameSize {
		t.max = n
	}
}

// Conn 返回底层连接（做 TLS、统计等高级操作时用）。
func (t *TCPConn) Conn() net.Conn { return t.c }

// Send 发送一条消息。
func (t *TCPConn) Send(b []byte) error {
	if t == nil || t.c == nil {
		return ErrConnNil
	}
	if t.IsClosed() {
		return ErrClosed
	}
	if len(b) > t.max {
		return ErrFrameTooLarge
	}
	t.wmu.Lock()
	defer t.wmu.Unlock()
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(b)))
	if _, err := t.c.Write(hdr[:]); err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	_, err := t.c.Write(b)
	return err
}

// SendString 发送字符串消息。
func (t *TCPConn) SendString(s string) error { return t.Send([]byte(s)) }

// SendJSON 把 v 序列化成 JSON 后发送。
func (t *TCPConn) SendJSON(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return t.Send(b)
}

// Recv 接收一条消息（只给单个读协程用）。
func (t *TCPConn) Recv() ([]byte, error) {
	if t == nil || t.c == nil {
		return nil, ErrConnNil
	}
	var hdr [4]byte
	if _, err := io.ReadFull(t.c, hdr[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if int(n) > t.max {
		return nil, ErrFrameTooLarge
	}
	if n == 0 {
		return []byte{}, nil
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(t.c, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// RecvString 接收一条消息并转成字符串。
func (t *TCPConn) RecvString() (string, error) {
	b, err := t.Recv()
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// RecvJSON 接收一条消息并按 JSON 解析到 v。
func (t *TCPConn) RecvJSON(v any) error {
	b, err := t.Recv()
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// LocalAddr 本端地址。
func (t *TCPConn) LocalAddr() string {
	if t == nil || t.c == nil || t.c.LocalAddr() == nil {
		return ""
	}
	return t.c.LocalAddr().String()
}

// RemoteAddr 对端地址。
func (t *TCPConn) RemoteAddr() string {
	if t == nil || t.c == nil || t.c.RemoteAddr() == nil {
		return ""
	}
	return t.c.RemoteAddr().String()
}

// SetDeadline 设置读写总超时。
func (t *TCPConn) SetDeadline(tm time.Time) error {
	if t == nil || t.c == nil {
		return ErrConnNil
	}
	return t.c.SetDeadline(tm)
}

// SetReadDeadline 设置读超时。
func (t *TCPConn) SetReadDeadline(tm time.Time) error {
	if t == nil || t.c == nil {
		return ErrConnNil
	}
	return t.c.SetReadDeadline(tm)
}

// SetWriteDeadline 设置写超时。
func (t *TCPConn) SetWriteDeadline(tm time.Time) error {
	if t == nil || t.c == nil {
		return ErrConnNil
	}
	return t.c.SetWriteDeadline(tm)
}

// IsClosed 连接是否已关闭。
func (t *TCPConn) IsClosed() bool {
	if t == nil {
		return true
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.dead
}

// Close 关闭连接（可重复调用）。
func (t *TCPConn) Close() error {
	if t == nil || t.c == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.dead {
		return nil
	}
	t.dead = true
	return t.c.Close()
}

// DialTCP 拨号并返回分帧连接；timeout<=0 时用 DefaultDialTimeout。
func DialTCP(addr string, timeout time.Duration) (*TCPConn, error) {
	if timeout <= 0 {
		timeout = DefaultDialTimeout
	}
	c, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	return NewTCPConn(c), nil
}

// DialTCPContext 带 context 的拨号（取消 / 超时由 ctx 控制）。
func DialTCPContext(ctx context.Context, addr string) (*TCPConn, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	return NewTCPConn(c), nil
}

// TCPListener TCP 监听器，Accept 得到分帧连接。
type TCPListener struct {
	ln net.Listener
}

// ListenTCP 监听 addr（如 ":9000" 或 "127.0.0.1:9000"）。
func ListenTCP(addr string) (*TCPListener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &TCPListener{ln: ln}, nil
}

// ListenTCPConn 包装已有 net.Listener（做 TLS 监听时用 tls.Listen 得到后再包）。
func ListenTCPConn(ln net.Listener) *TCPListener { return &TCPListener{ln: ln} }

// Accept 接受一条连接并包装成分帧连接。
func (l *TCPListener) Accept() (*TCPConn, error) {
	c, err := l.ln.Accept()
	if err != nil {
		return nil, err
	}
	return NewTCPConn(c), nil
}

// AcceptWithTimeout 带超时的 Accept；超时返回的 err 满足 net.Error.Timeout()。
func (l *TCPListener) AcceptWithTimeout(d time.Duration) (*TCPConn, error) {
	if tl, ok := l.ln.(*net.TCPListener); ok && d > 0 {
		_ = tl.SetDeadline(time.Now().Add(d))
		defer func() { _ = tl.SetDeadline(time.Time{}) }()
	}
	return l.Accept()
}

// Addr 监听地址（"0.0.0.0:0" 这类会返回实际端口）。
func (l *TCPListener) Addr() string {
	if l == nil || l.ln == nil {
		return ""
	}
	return l.ln.Addr().String()
}

// Listener 返回底层 net.Listener（交给 http.Server、grpcx.Server 等需要
// net.Listener 的组件时用）。
func (l *TCPListener) Listener() net.Listener {
	if l == nil {
		return nil
	}
	return l.ln
}

// Close 关闭监听。
func (l *TCPListener) Close() error {
	if l == nil || l.ln == nil {
		return nil
	}
	return l.ln.Close()
}
