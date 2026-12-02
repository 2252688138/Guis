// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package grpcx_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/2252688138/Guis/grpcx"
)

type helloReq struct {
	Text string `json:"text"`
}

type helloResp struct {
	Text string `json:"text"`
}

// startServer 起一个明文 h2c 服务端，返回地址与关闭函数。
func startServer(t *testing.T, srv *grpcx.Server) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.Serve(ln)
	}()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		<-done
	})
	return ln.Addr().String()
}

func TestUnaryEchoWithMetadata(t *testing.T) {
	srv := grpcx.NewServer()
	var gotToken string
	grpcx.RegisterUnary(srv, "/echo.Echo/Say", func(ctx context.Context, req *helloReq) (*helloResp, error) {
		return &helloResp{Text: "echo: " + req.Text}, nil
	})
	srv.RegisterUnary("/echo.Echo/Auth", func(ctx context.Context, raw []byte, md grpcx.Metadata) ([]byte, error) {
		gotToken = md.Get("x-token")
		return []byte(`{"text":"ok"}`), nil
	})
	addr := startServer(t, srv)

	c, err := grpcx.Dial(addr)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	var resp helloResp
	if err := c.Invoke(context.Background(), "/echo.Echo/Say", &helloReq{Text: "hi"}, &resp); err != nil {
		t.Fatalf("调用失败: %v", err)
	}
	if resp.Text != "echo: hi" {
		t.Fatalf("响应异常: %+v", resp)
	}

	// 泛型便利函数 + metadata 透传
	got, err := grpcx.Invoke[helloReq, helloResp](context.Background(), c, "/echo.Echo/Auth",
		&helloReq{}, grpcx.WithCallHeader("x-token", "secret"))
	if err != nil {
		t.Fatalf("带 metadata 调用失败: %v", err)
	}
	if got.Text != "ok" {
		t.Fatalf("响应异常: %+v", got)
	}
	if gotToken != "secret" {
		t.Fatalf("服务端未收到 metadata，得到 %q", gotToken)
	}
}

func TestUnaryStatusAndMessages(t *testing.T) {
	srv := grpcx.NewServer()
	grpcx.RegisterUnary(srv, "/echo.Echo/Fail", func(ctx context.Context, req *helloReq) (*helloResp, error) {
		return nil, grpcx.Errorf(grpcx.NotFound, "找不到用户 %s（中文也要能传）", req.Text)
	})
	addr := startServer(t, srv)

	c, err := grpcx.Dial(addr)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	err = c.Invoke(context.Background(), "/echo.Echo/Fail", &helloReq{Text: "u1"}, nil)
	if err == nil {
		t.Fatal("应返回错误")
	}
	if !grpcx.Is(err, grpcx.NotFound) {
		t.Fatalf("状态码应为 NotFound，实际 %v（code=%v）", err, grpcx.CodeOf(err))
	}
	if !strings.Contains(err.Error(), "找不到用户 u1") {
		t.Fatalf("错误描述未正确透传: %v", err)
	}

	// 未注册方法
	err = c.Invoke(context.Background(), "/echo.Echo/Nope", &helloReq{}, nil)
	if !grpcx.Is(err, grpcx.Unimplemented) {
		t.Fatalf("未注册方法应返回 Unimplemented，实际 %v", err)
	}
}

func TestServerStream(t *testing.T) {
	srv := grpcx.NewServer()
	srv.RegisterStream("/echo.Echo/Feed", func(st *grpcx.ServerStream) error {
		for i := 0; i < 3; i++ {
			if err := st.SendMsg(&helloResp{Text: "item"}); err != nil {
				return err
			}
		}
		st.SetTrailer(grpcx.NewMetadata("x-count", "3"))
		return nil
	})
	addr := startServer(t, srv)

	c, err := grpcx.Dial(addr)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	st, err := c.NewStream(context.Background(), "/echo.Echo/Feed")
	if err != nil {
		t.Fatalf("建流失败: %v", err)
	}
	defer st.Close()
	if err := st.CloseSend(); err != nil {
		t.Fatalf("CloseSend 失败: %v", err)
	}

	n := 0
	for {
		var item helloResp
		err := st.RecvMsg(&item)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("收取消息失败: %v", err)
		}
		if item.Text != "item" {
			t.Fatalf("消息异常: %+v", item)
		}
		n++
	}
	if n != 3 {
		t.Fatalf("应收到 3 条消息，实际 %d", n)
	}
	if got := st.Trailer().Get("x-count"); got != "3" {
		t.Fatalf("trailer 未收到，得到 %q", got)
	}
}

func TestClientStreamAndBidi(t *testing.T) {
	srv := grpcx.NewServer()
	// 客户端流：收完所有消息后回一条汇总
	srv.RegisterStream("/echo.Echo/Sum", func(st *grpcx.ServerStream) error {
		sum := 0
		for {
			var req helloReq
			err := st.RecvMsg(&req)
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return err
			}
			sum += len(req.Text)
		}
		return st.SendMsg(&helloResp{Text: strings.Repeat("x", sum)})
	})
	// 双向流：收到什么立刻回什么
	srv.RegisterStream("/echo.Echo/Chat", func(st *grpcx.ServerStream) error {
		for {
			var req helloReq
			err := st.RecvMsg(&req)
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			if err := st.SendMsg(&helloResp{Text: "re:" + req.Text}); err != nil {
				return err
			}
		}
	})
	addr := startServer(t, srv)

	c, err := grpcx.Dial(addr)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	// 客户端流
	st, err := c.NewStream(context.Background(), "/echo.Echo/Sum")
	if err != nil {
		t.Fatalf("建流失败: %v", err)
	}
	for _, s := range []string{"ab", "cde", "f"} {
		if err := st.SendMsg(&helloReq{Text: s}); err != nil {
			t.Fatalf("发送失败: %v", err)
		}
	}
	if err := st.CloseSend(); err != nil {
		t.Fatalf("CloseSend 失败: %v", err)
	}
	var sumResp helloResp
	if err := st.RecvMsg(&sumResp); err != nil {
		t.Fatalf("收取汇总失败: %v", err)
	}
	if len(sumResp.Text) != 6 {
		t.Fatalf("汇总长度应为 6，实际 %d", len(sumResp.Text))
	}
	if err := st.RecvMsg(&helloResp{}); !errors.Is(err, io.EOF) {
		t.Fatalf("流结束应返回 io.EOF，实际 %v", err)
	}
	st.Close()

	// 双向流
	bd, err := c.NewStream(context.Background(), "/echo.Echo/Chat")
	if err != nil {
		t.Fatalf("建双向流失败: %v", err)
	}
	defer bd.Close()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			if err := bd.SendMsg(&helloReq{Text: "ping"}); err != nil {
				t.Errorf("发送失败: %v", err)
				return
			}
		}
		_ = bd.CloseSend()
	}()
	for i := 0; i < 5; i++ {
		var reply helloResp
		if err := bd.RecvMsg(&reply); err != nil {
			t.Fatalf("收取失败: %v", err)
		}
		if reply.Text != "re:ping" {
			t.Fatalf("回复异常: %+v", reply)
		}
	}
	wg.Wait()
	if err := bd.RecvMsg(&helloResp{}); !errors.Is(err, io.EOF) {
		t.Fatalf("流结束应返回 io.EOF，实际 %v", err)
	}
}

func TestTimeoutAndInterceptor(t *testing.T) {
	var seenMethod string
	srv := grpcx.NewServer(grpcx.WithUnaryInterceptor(
		func(ctx context.Context, method string, req []byte, md grpcx.Metadata, next grpcx.UnaryHandler) ([]byte, error) {
			seenMethod = method
			if md.Get("x-block") == "1" {
				return nil, grpcx.New(grpcx.PermissionDenied, "被拦截器拒绝")
			}
			return next(ctx, req, md)
		}))
	grpcx.RegisterUnary(srv, "/echo.Echo/Slow", func(ctx context.Context, req *helloReq) (*helloResp, error) {
		select {
		case <-time.After(500 * time.Millisecond):
			return &helloResp{Text: "done"}, nil
		case <-ctx.Done():
			return nil, grpcx.FromError(ctx.Err())
		}
	})
	addr := startServer(t, srv)

	c, err := grpcx.Dial(addr)
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	err = c.Invoke(context.Background(), "/echo.Echo/Slow", &helloReq{}, nil, grpcx.WithCallTimeout(80*time.Millisecond))
	if !grpcx.Is(err, grpcx.DeadlineExceeded) {
		t.Fatalf("应超时，实际 %v", err)
	}
	if seenMethod != "/echo.Echo/Slow" {
		t.Fatalf("拦截器未拿到方法名，得到 %q", seenMethod)
	}

	err = c.Invoke(context.Background(), "/echo.Echo/Slow", &helloReq{}, nil, grpcx.WithCallHeader("x-block", "1"))
	if !grpcx.Is(err, grpcx.PermissionDenied) {
		t.Fatalf("拦截器应拒绝，实际 %v", err)
	}
}

func TestMaxMessageSizeAndRawCodec(t *testing.T) {
	srv := grpcx.NewServer(grpcx.WithServerCodec(grpcx.RawCodec{}), grpcx.WithServerMaxMessageSize(1024))
	srv.RegisterUnary("/raw.Echo/Bytes", func(ctx context.Context, raw []byte, md grpcx.Metadata) ([]byte, error) {
		return append([]byte("echo:"), raw...), nil
	})
	addr := startServer(t, srv)

	c, err := grpcx.Dial(addr, grpcx.WithCodec(grpcx.RawCodec{}), grpcx.WithMaxMessageSize(1024))
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()

	var out []byte
	if err := c.Invoke(context.Background(), "/raw.Echo/Bytes", []byte("payload"), &out); err != nil {
		t.Fatalf("RawCodec 调用失败: %v", err)
	}
	if string(out) != "echo:payload" {
		t.Fatalf("响应异常: %q", out)
	}

	// 超过上限：客户端本地就拦下
	big := make([]byte, 2048)
	err = c.Invoke(context.Background(), "/raw.Echo/Bytes", big, nil)
	if !grpcx.Is(err, grpcx.ResourceExhausted) {
		t.Fatalf("超大消息应返回 ResourceExhausted，实际 %v", err)
	}
}

func TestStatusHelpers(t *testing.T) {
	// 状态码名称与判定
	if grpcx.Unavailable.String() != "Unavailable" {
		t.Fatalf("Code.String 异常: %s", grpcx.Unavailable)
	}
	if grpcx.CodeOf(nil) != grpcx.OK {
		t.Fatal("nil 错误应为 OK")
	}
	wrapped := grpcx.Wrap(grpcx.Aborted, errors.New("db conflict"))
	if !errors.Is(wrapped, wrapped.Err) {
		t.Fatal("Wrap 应支持 errors.Is 穿透")
	}
	if grpcx.CodeOf(errors.New("plain")) != grpcx.Unknown {
		t.Fatal("普通错误应映射为 Unknown")
	}

	// metadata：-bin 走 base64、保留名被过滤
	md := grpcx.NewMetadata("X-Trace", "abc")
	md.Add("x-bin", string([]byte{0, 1, 2, 3}))
	if md.Get("x-trace") != "abc" {
		t.Fatalf("键应统一小写: %+v", md)
	}
	if got := md.GetAll("x-trace"); len(got) != 1 {
		t.Fatalf("GetAll 异常: %v", got)
	}
	clone := md.Clone()
	clone.Set("x-trace", "changed")
	if md.Get("x-trace") != "abc" {
		t.Fatal("Clone 应为深拷贝")
	}

	// 超时编解码往返（通过一次真实调用间接验证已在其它用例覆盖）
	if grpcx.MaxMessageSize <= 0 {
		t.Fatal("MaxMessageSize 应为正值")
	}
}

func TestDialErrors(t *testing.T) {
	if _, err := grpcx.Dial(""); err == nil {
		t.Fatal("空地址应报错")
	}
	// 连接不存在的端口：应得到 Unavailable 类错误
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	c, err := grpcx.Dial(addr, grpcx.WithDialTimeout(300*time.Millisecond))
	if err != nil {
		t.Fatalf("拨号失败: %v", err)
	}
	defer c.Close()
	err = c.Invoke(context.Background(), "/x/y", &helloReq{}, nil, grpcx.WithCallTimeout(time.Second))
	if err == nil {
		t.Fatal("连接不存在的服务应报错")
	}
	if code := grpcx.CodeOf(err); code != grpcx.Unavailable && code != grpcx.DeadlineExceeded {
		t.Fatalf("状态码应为 Unavailable/DeadlineExceeded，实际 %v（%v）", code, err)
	}
}

// genSelfSigned 生成一份自签证书文件（含 127.0.0.1 SAN），供 TLS 回环测试用。
func genSelfSigned(t *testing.T) (certFile, keyFile string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("生成私钥失败: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "localhost"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("签发证书失败: %v", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatalf("序列化私钥失败: %v", err)
	}
	dir := t.TempDir()
	certFile = filepath.Join(dir, "cert.pem")
	keyFile = filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatalf("写证书失败: %v", err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatalf("写私钥失败: %v", err)
	}
	return certFile, keyFile
}

func TestTLSRoundTrip(t *testing.T) {
	certFile, keyFile := genSelfSigned(t)

	srv := grpcx.NewServer()
	grpcx.RegisterUnary(srv, "/echo.Echo/Say", func(ctx context.Context, req *helloReq) (*helloResp, error) {
		return &helloResp{Text: "tls: " + req.Text}, nil
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.ServeTLS(ln, certFile, keyFile)
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		<-done
	}()

	c, err := grpcx.Dial(ln.Addr().String(), grpcx.WithInsecureSkipVerify())
	if err != nil {
		t.Fatalf("TLS 拨号失败: %v", err)
	}
	defer c.Close()

	var out helloResp
	if err := c.Invoke(context.Background(), "/echo.Echo/Say", &helloReq{Text: "hi"}, &out); err != nil {
		t.Fatalf("TLS 调用失败: %v", err)
	}
	if out.Text != "tls: hi" {
		t.Fatalf("响应异常: %+v", out)
	}

	// 走 https:// 前缀同样可用
	c2, err := grpcx.Dial("https://"+ln.Addr().String(), grpcx.WithInsecureSkipVerify())
	if err != nil {
		t.Fatalf("TLS 拨号失败: %v", err)
	}
	defer c2.Close()
	if err := c2.Invoke(context.Background(), "/echo.Echo/Say", &helloReq{Text: "x"}, &out); err != nil {
		t.Fatalf("https 前缀调用失败: %v", err)
	}
}
