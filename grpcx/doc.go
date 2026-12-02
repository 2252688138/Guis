// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

// Package grpcx 是框架内置的轻量 gRPC 客户端与服务端，补齐 httpc 只做 HTTP、netx
// 只做裸传输之间的空白。
//
// 设计目标：不引入 google.golang.org/grpc，只用标准库的 HTTP/2 实现 gRPC 线协议
// （HTTP/2 + 长度前缀分帧 + grpc-status trailer），既能连标准 gRPC 服务，也能在
// 自己的进程里起一个 gRPC 服务端。序列化走可插拔 Codec（默认 JSON，可换 protobuf）。
//
// 能力一览：
//   - 传输：明文 h2c（prior knowledge）与 TLS；服务端同样两种都支持；
//   - 调用：Unary（Invoke）、客户端流 / 服务端流 / 双向流（NewStream）；
//   - 语义：状态码与 Status 错误、metadata（含 -bin 二进制键）、grpc-timeout 双向透传、
//     trailer 自定义、单条消息大小上限；
//   - 无第三方依赖：HTTP/2 由 net/http 的 Protocols（Go 1.24+）提供，不需要 x/net。
//
// # 快速上手
//
// 服务端（明文 h2c）：
//
//	srv := grpcx.NewServer()
//	grpcx.RegisterUnary(srv, "/echo.Echo/Say", func(ctx context.Context, req *SayRequest) (*SayReply, error) {
//		return &SayReply{Text: "echo: " + req.Text}, nil
//	})
//	ln, _ := netx.ListenTCP(":50051")
//	log.Fatal(srv.Serve(ln.Listener()))
//
// 客户端：
//
//	c, err := grpcx.Dial("127.0.0.1:50051") // 默认明文；要 TLS 用 grpcx.WithTLS
//	if err != nil { return err }
//	defer c.Close()
//	var reply SayReply
//	err = c.Invoke(context.Background(), "/echo.Echo/Say", &SayRequest{Text: "hi"}, &reply)
//	switch {
//	case err == nil: // 成功
//	case grpcx.Is(err, grpcx.NotFound): // 业务状态
//	}
//
// 服务端流（NewStream）：
//
//	st, _ := c.NewStream(ctx, "/echo.Echo/Feed")
//	defer st.Close()
//	_ = st.CloseSend()
//	for {
//		var item Item
//		if err := st.RecvMsg(&item); err == io.EOF { break } else if err != nil { return err }
//	}
//
// # 与标准 gRPC 的差异
//
// 线协议一致（HTTP/2 + 5 字节帧头 + grpc-status trailer），但本包不实现：
// 消息压缩（grpc-encoding）、健康检查 / 反射服务、拦截器链的完整语义、
// 连接级负载均衡与重试策略。需要这些能力时请直接引入官方 grpc-go。
package grpcx
