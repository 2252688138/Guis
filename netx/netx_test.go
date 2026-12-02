// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package netx_test

import (
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/2252688138/Guis/netx"
)

func TestTCPEchoRoundTrip(t *testing.T) {
	ln, err := netx.ListenTCP("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	defer ln.Close()

	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		for {
			msg, err := c.Recv()
			if err != nil {
				return
			}
			if err := c.Send(append([]byte("echo:"), msg...)); err != nil {
				return
			}
		}
	}()

	c, err := netx.DialTCP(ln.Addr(), 3*time.Second)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	// 连发多条验证分帧不会粘连
	for _, s := range []string{"a", "hello", ""} {
		if err := c.SendString(s); err != nil {
			t.Fatalf("发送 %q 失败: %v", s, err)
		}
		got, err := c.RecvString()
		if err != nil {
			t.Fatalf("接收失败: %v", err)
		}
		if want := "echo:" + s; got != want {
			t.Fatalf("回显不一致: 得到 %q 期望 %q", got, want)
		}
	}
}

func TestTCPJSONAndConcurrentSend(t *testing.T) {
	ln, err := netx.ListenTCP("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	defer ln.Close()

	const n = 20
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		for i := 0; i < n; i++ {
			var msg map[string]int
			if err := c.RecvJSON(&msg); err != nil {
				return
			}
			if err := c.SendJSON(msg); err != nil {
				return
			}
		}
	}()

	c, err := netx.DialTCP(ln.Addr(), 3*time.Second)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	// 并发发送：靠内部写锁保证帧不交错
	var swg sync.WaitGroup
	for i := 0; i < n; i++ {
		swg.Add(1)
		go func(i int) {
			defer swg.Done()
			if err := c.SendJSON(map[string]int{"i": i}); err != nil {
				t.Errorf("并发发送失败: %v", err)
			}
		}(i)
	}
	swg.Wait()

	sum := 0
	for i := 0; i < n; i++ {
		var msg map[string]int
		if err := c.RecvJSON(&msg); err != nil {
			t.Fatalf("接收失败: %v", err)
		}
		sum += msg["i"]
	}
	if want := n * (n - 1) / 2; sum != want {
		t.Fatalf("收到的 i 之和 = %d，期望 %d", sum, want)
	}
	wg.Wait()
}

func TestTCPFrameTooLargeAndTimeout(t *testing.T) {
	ln, err := netx.ListenTCP("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	defer ln.Close()
	go func() {
		if c, err := ln.Accept(); err == nil {
			time.Sleep(300 * time.Millisecond)
			c.Close()
		}
	}()

	c, err := netx.DialTCP(ln.Addr(), 3*time.Second)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	c.SetMaxFrameSize(16)
	if err := c.Send(make([]byte, 17)); !errors.Is(err, netx.ErrFrameTooLarge) {
		t.Fatalf("超长帧应返回 ErrFrameTooLarge，实际 %v", err)
	}

	// 读超时
	if err := c.SetReadDeadline(time.Now().Add(60 * time.Millisecond)); err != nil {
		t.Fatalf("设置读超时失败: %v", err)
	}
	if _, err := c.Recv(); err == nil {
		t.Fatal("读超时应返回错误")
	}

	// 关闭后发送
	_ = c.Close()
	if err := c.Send([]byte("x")); !errors.Is(err, netx.ErrClosed) {
		t.Fatalf("关闭后发送应返回 ErrClosed，实际 %v", err)
	}
	if !c.IsClosed() {
		t.Fatal("IsClosed 应为 true")
	}
}

func TestTCPListenerCloseStopsAccept(t *testing.T) {
	ln, err := netx.ListenTCP("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	if ln.Addr() == "" {
		t.Fatal("Addr 不应为空")
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("关闭监听失败: %v", err)
	}
	if _, err := ln.Accept(); err == nil {
		t.Fatal("关闭后 Accept 应报错")
	}
}

func TestUDPEchoRoundTrip(t *testing.T) {
	l, err := netx.ListenUDP("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听 UDP 失败: %v", err)
	}
	defer l.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 3; i++ {
			p, err := l.Recv()
			if err != nil {
				return
			}
			if err := l.SendTo(append([]byte("echo:"), p.Data...), p.Addr); err != nil {
				return
			}
		}
	}()

	c, err := netx.DialUDP(l.Addr(), 2*time.Second)
	if err != nil {
		t.Fatalf("拨号 UDP 失败: %v", err)
	}
	defer c.Close()

	for _, s := range []string{"ping", "中文消息", ""} {
		if err := c.SendString(s); err != nil {
			t.Fatalf("发送 %q 失败: %v", s, err)
		}
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		got, err := c.Recv()
		if err != nil {
			t.Fatalf("接收失败: %v", err)
		}
		if want := "echo:" + s; string(got) != want {
			t.Fatalf("回显不一致: 得到 %q 期望 %q", got, want)
		}
	}
	<-done
}

func TestUDPServeMultipleClients(t *testing.T) {
	l, err := netx.ListenUDP("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听 UDP 失败: %v", err)
	}
	defer l.Close()

	var mu sync.Mutex
	seen := map[string]int{}
	go func() {
		_ = l.Serve(func(p netx.Packet) {
			mu.Lock()
			seen[p.Addr.String()]++
			mu.Unlock()
			_ = l.SendJSONTo(map[string]string{"from": p.Addr.String()}, p.Addr)
		})
	}()

	c1, err := netx.DialUDP(l.Addr(), 2*time.Second)
	if err != nil {
		t.Fatalf("客户端 1 拨号失败: %v", err)
	}
	defer c1.Close()
	c2, err := netx.DialUDP(l.Addr(), 2*time.Second)
	if err != nil {
		t.Fatalf("客户端 2 拨号失败: %v", err)
	}
	defer c2.Close()

	for _, c := range []*netx.UDPConn{c1, c2} {
		if err := c.SendString("hi"); err != nil {
			t.Fatalf("发送失败: %v", err)
		}
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		var reply map[string]string
		if err := c.RecvJSON(&reply); err != nil {
			t.Fatalf("接收失败: %v", err)
		}
		if reply["from"] == "" {
			t.Fatal("回包缺少来源地址")
		}
	}

	// Serve 退出：Close 后返回 nil
	if err := l.Close(); err != nil {
		t.Fatalf("关闭失败: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 {
		t.Fatalf("应看到 2 个客户端，实际 %d（%v）", len(seen), seen)
	}
}

func TestUDPDeadlineAndClose(t *testing.T) {
	l, err := netx.ListenUDP("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听 UDP 失败: %v", err)
	}
	defer l.Close()

	if err := l.SetReadDeadline(time.Now().Add(40 * time.Millisecond)); err != nil {
		t.Fatalf("设置读超时失败: %v", err)
	}
	if _, err := l.Recv(); err == nil {
		t.Fatal("读超时应返回错误")
	} else if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
		t.Fatalf("应为超时错误，实际 %v", err)
	}

	// 空地址回发应报错
	if err := l.SendTo([]byte("x"), nil); err == nil {
		t.Fatal("空目标地址应报错")
	}
	if err := l.SendToAddr([]byte("x"), "127.0.0.1:1"); err != nil {
		t.Fatalf("按地址发送失败: %v", err)
	}

	c, err := netx.DialUDP(l.Addr(), 2*time.Second)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	if err := c.SendString("still-open"); err != nil {
		t.Fatalf("发送失败: %v", err)
	}
	_ = c.Close()
	if err := c.Send([]byte("x")); !errors.Is(err, netx.ErrClosed) {
		t.Fatalf("关闭后发送应返回 ErrClosed，实际 %v", err)
	}
	_ = c.Close() // 重复关闭不应报错
	if !c.IsClosed() {
		t.Fatal("IsClosed 应为 true")
	}

	// 监听端此时仍可用：之前发的那一包应能收到
	_ = l.SetReadDeadline(time.Now().Add(2 * time.Second))
	if p, err := l.Recv(); err != nil || string(p.Data) != "still-open" {
		t.Fatalf("监听端收包异常: err=%v data=%q", err, p.Data)
	}
}

func TestLocalIPv4(t *testing.T) {
	ip, err := netx.LocalIPv4()
	if err != nil {
		t.Skipf("本机无局域网 IPv4：%v", err)
	}
	if net.ParseIP(ip) == nil {
		t.Fatalf("返回的地址非法: %q", ip)
	}
}
