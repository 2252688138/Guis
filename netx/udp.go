// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package netx

import (
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"
)

const (
	// MaxDatagramSize UDP 单包载荷上限（IPv4 UDP 理论最大值）。实际可用值受
	// 链路 MTU 限制（局域网上千字节较稳妥），需要发大消息请改用 TCP 或自行分片。
	MaxDatagramSize = 65507
)

// growReadBuf 返回容量至少 n 的读缓冲（容量够时原地复用）。
func growReadBuf(b []byte, n int) []byte {
	if cap(b) >= n {
		return b[:n]
	}
	return make([]byte, n)
}

// UDPConn 是已“连接”的 UDP 套接字：Send / Recv 只与拨号时的对端通信。
type UDPConn struct {
	c   *net.UDPConn
	max int
	// rbuf 收包复用缓冲（Recv 约定单协程调用，无须加锁）
	rbuf []byte
	mu   sync.Mutex
	dead bool
}

// NewUDPConn 把已有 UDP 套接字包装成连接式收发器。max 为单包上限（<=0 用 MaxDatagramSize）。
func NewUDPConn(c *net.UDPConn, max int) *UDPConn {
	if max <= 0 || max > MaxDatagramSize {
		max = MaxDatagramSize
	}
	return &UDPConn{c: c, max: max}
}

// DialUDP 拨号到 addr（如 "127.0.0.1:9001"）；timeout<=0 时用 DefaultDialTimeout。
// UDP 无握手，拨号只做地址解析与本地套接字创建，因此不会因为对端不在线而失败。
func DialUDP(addr string, timeout time.Duration) (*UDPConn, error) {
	if timeout <= 0 {
		timeout = DefaultDialTimeout
	}
	// 走 Dialer 而不是 net.DialUDP：这样 timeout 才真正生效
	// （地址解析与本地套接字创建都受它约束；旧实现里 timeout 赋值后从未使用）。
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial("udp", addr)
	if err != nil {
		return nil, err
	}
	c, ok := conn.(*net.UDPConn)
	if !ok {
		_ = conn.Close()
		return nil, errors.New("netx: 拨号结果不是 UDP 连接")
	}
	return NewUDPConn(c, MaxDatagramSize), nil
}

// Send 发送一个数据报。
func (u *UDPConn) Send(b []byte) error {
	if u == nil || u.c == nil {
		return ErrConnNil
	}
	if u.IsClosed() {
		return ErrClosed
	}
	if len(b) > u.max {
		return ErrFrameTooLarge
	}
	_, err := u.c.Write(b)
	return err
}

// SendString 发送字符串。
func (u *UDPConn) SendString(s string) error { return u.Send([]byte(s)) }

// SendJSON 把 v 序列化成 JSON 发送。
func (u *UDPConn) SendJSON(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return u.Send(b)
}

// Recv 接收一个数据报（单协程调用）。缓冲区大小由 NewUDPConn 的 max 决定。
func (u *UDPConn) Recv() ([]byte, error) {
	if u == nil || u.c == nil {
		return nil, ErrConnNil
	}
	// 复用内部读缓冲：旧实现每次接收都 make 一个 max（默认 64KB）大小的切片，
	// 高频收包时是纯垃圾。现在内部缓冲常驻，只有返回值按实际包长拷贝。
	u.rbuf = growReadBuf(u.rbuf, u.max)
	n, err := u.c.Read(u.rbuf)
	if err != nil {
		return nil, err
	}
	out := make([]byte, n)
	copy(out, u.rbuf[:n])
	return out, nil
}

// RecvString 接收一个数据报并转成字符串。
func (u *UDPConn) RecvString() (string, error) {
	b, err := u.Recv()
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// RecvJSON 接收一个数据报并按 JSON 解析到 v。
func (u *UDPConn) RecvJSON(v any) error {
	b, err := u.Recv()
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// LocalAddr 本端地址。
func (u *UDPConn) LocalAddr() string {
	if u == nil || u.c == nil || u.c.LocalAddr() == nil {
		return ""
	}
	return u.c.LocalAddr().String()
}

// RemoteAddr 对端地址。
func (u *UDPConn) RemoteAddr() string {
	if u == nil || u.c == nil || u.c.RemoteAddr() == nil {
		return ""
	}
	return u.c.RemoteAddr().String()
}

// SetDeadline 设置读写超时。
func (u *UDPConn) SetDeadline(t time.Time) error {
	if u == nil || u.c == nil {
		return ErrConnNil
	}
	return u.c.SetDeadline(t)
}

// SetReadDeadline 设置读超时。
func (u *UDPConn) SetReadDeadline(t time.Time) error {
	if u == nil || u.c == nil {
		return ErrConnNil
	}
	return u.c.SetReadDeadline(t)
}

// SetWriteDeadline 设置写超时。
func (u *UDPConn) SetWriteDeadline(t time.Time) error {
	if u == nil || u.c == nil {
		return ErrConnNil
	}
	return u.c.SetWriteDeadline(t)
}

// IsClosed 是否已关闭。
func (u *UDPConn) IsClosed() bool {
	if u == nil {
		return true
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.dead
}

// Close 关闭套接字（可重复调用）。
func (u *UDPConn) Close() error {
	if u == nil || u.c == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.dead {
		return nil
	}
	u.dead = true
	return u.c.Close()
}

// Packet 一条收到的 UDP 报文及其来源地址。
type Packet struct {
	// Data 报文内容（每次 Recv 新分配的切片）。
	Data []byte
	// Addr 来源地址，可直接作为 SendTo 的参数回发。
	Addr *net.UDPAddr
}

// String 便于日志输出：地址 + 长度。
func (p Packet) String() string {
	addr := ""
	if p.Addr != nil {
		addr = p.Addr.String()
	}
	return addr
}

// UDPListener 是监听式 UDP 套接字：一个套接字与多个客户端通信，
// Recv 返回来源地址，SendTo 按地址回发。
type UDPListener struct {
	c   *net.UDPConn
	max int
	// rbuf 收包复用缓冲（Recv 约定单协程调用，无须加锁）
	rbuf []byte
	wmu  sync.Mutex
	mu   sync.Mutex
	dead bool
}

// ListenUDP 监听 addr（如 ":9001" 或 "127.0.0.1:9001"）。
func ListenUDP(addr string) (*UDPListener, error) {
	la, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}
	c, err := net.ListenUDP("udp", la)
	if err != nil {
		return nil, err
	}
	return &UDPListener{c: c, max: MaxDatagramSize}, nil
}

// NewUDPListener 包装已有 UDP 套接字（例如自行 bind 到固定地址后复用）。
func NewUDPListener(c *net.UDPConn, max int) *UDPListener {
	if max <= 0 || max > MaxDatagramSize {
		max = MaxDatagramSize
	}
	return &UDPListener{c: c, max: max}
}

// SetMaxDatagram 调整单包读取上限（<=0 或超过 MaxDatagramSize 时忽略）。
func (l *UDPListener) SetMaxDatagram(n int) {
	if n > 0 && n <= MaxDatagramSize {
		l.max = n
	}
}

// Recv 接收一个数据报并返回来源地址（单协程调用）。
func (l *UDPListener) Recv() (Packet, error) {
	if l == nil || l.c == nil {
		return Packet{}, ErrConnNil
	}
	if l.isClosed() {
		return Packet{}, ErrClosed
	}
	// 同 UDPConn.Recv：复用读缓冲，只按实际包长拷贝返回。
	l.rbuf = growReadBuf(l.rbuf, l.max)
	n, addr, err := l.c.ReadFromUDP(l.rbuf)
	if err != nil {
		return Packet{}, err
	}
	out := make([]byte, n)
	copy(out, l.rbuf[:n])
	return Packet{Data: out, Addr: addr}, nil
}

// SendTo 向 addr 回发一个数据报。
func (l *UDPListener) SendTo(b []byte, addr *net.UDPAddr) error {
	if l == nil || l.c == nil {
		return ErrConnNil
	}
	if l.isClosed() {
		return ErrClosed
	}
	if addr == nil {
		return errors.New("netx: 目标地址为空")
	}
	if len(b) > l.max {
		return ErrFrameTooLarge
	}
	l.wmu.Lock()
	defer l.wmu.Unlock()
	_, err := l.c.WriteToUDP(b, addr)
	return err
}

// SendToAddr 按 "host:port" 回发一个数据报。
func (l *UDPListener) SendToAddr(b []byte, addr string) error {
	if l == nil || l.c == nil {
		return ErrConnNil
	}
	ra, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return err
	}
	return l.SendTo(b, ra)
}

// SendJSONTo 把 v 序列化成 JSON 后发往 addr。
func (l *UDPListener) SendJSONTo(v any, addr *net.UDPAddr) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return l.SendTo(b, addr)
}

// Serve 循环收包并顺序交给 handler（保持到达顺序；handler 内耗时操作请自行起协程）。
// 读超时错误不会退出循环（便于配合 SetReadDeadline 做周期检查），
// 其余错误或 Close 后返回 nil/错误。
func (l *UDPListener) Serve(handler func(Packet)) error {
	if l == nil || l.c == nil {
		return ErrConnNil
	}
	for {
		p, err := l.Recv()
		if err != nil {
			if l.isClosed() {
				return nil
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		if handler != nil {
			handler(p)
		}
	}
}

// Addr 监听地址（":0" 这类会返回实际端口）。
func (l *UDPListener) Addr() string {
	if l == nil || l.c == nil || l.c.LocalAddr() == nil {
		return ""
	}
	return l.c.LocalAddr().String()
}

// Conn 返回底层 UDP 套接字（设置额外 socket 选项、做多播等高级操作时用）。
func (l *UDPListener) Conn() *net.UDPConn {
	if l == nil {
		return nil
	}
	return l.c
}

// SetReadDeadline 设置读超时（配合 Serve 做周期性退出判断）。
func (l *UDPListener) SetReadDeadline(t time.Time) error {
	if l == nil || l.c == nil {
		return ErrConnNil
	}
	return l.c.SetReadDeadline(t)
}

// Close 关闭监听（Serve 会随即返回）。
func (l *UDPListener) Close() error {
	if l == nil || l.c == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.dead {
		return nil
	}
	l.dead = true
	return l.c.Close()
}

func (l *UDPListener) isClosed() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.dead
}

// LocalIPv4 返回本机第一个非回环、非链路本地（169.254/16）的 IPv4 地址，
// 用于把监听地址拼成局域网可访问的 "ip:port"。找不到时返回错误。
func LocalIPv4() (string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	for _, ifi := range ifaces {
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipnet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			return ip4.String(), nil
		}
	}
	return "", errors.New("netx: 未找到可用的局域网 IPv4 地址")
}
