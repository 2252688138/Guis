<!-- group: 系统能力 -->
# gRPC 客户端与服务端 · github.com/2252688138/Guis/grpcx

`github.com/2252688138/Guis/grpcx` 是不带 `google.golang.org/grpc` 的轻量 gRPC：直接用标准库的 HTTP/2 实现 gRPC 线协议（HTTP/2 + 长度前缀分帧 + `grpc-status` trailer），既能连标准 gRPC 服务，也能在自己进程里起一个 gRPC 服务端。

序列化走可插拔 `Codec`：默认 `JSONCodec`，需要 protobuf 时注入自己的 codec。整个包零第三方依赖。

```go
import "github.com/2252688138/Guis/grpcx"
```

## 1. 服务端（明文 h2c）

```go
srv := grpcx.NewServer() // 或 NewServer(grpcx.WithServerCodec(...))

grpcx.RegisterUnary(srv, "/echo.Echo/Say", func(ctx context.Context, req *SayRequest) (*SayReply, error) {
    if req.Text == "" {
        return nil, grpcx.Wrap(grpcx.InvalidArgument, errors.New("text 不能为空"))
    }
    return &SayReply{Text: "echo: " + req.Text}, nil
})

ln, err := netx.ListenTCP(":50051") // 明文 h2c：用裸 TCP 监听
if err != nil {
    return err
}
log.Fatal(srv.Serve(ln.Listener()))
```

也可以直接挂到 `net/http`：`srv.Handler()` 作为 `http.Handler`，或 `srv.ServeHTTP`；TLS 用 `ServeTLS` / `ListenAndServeTLS` / `WithServerTLS`。

## 2. 客户端 · Unary

```go
c, err := grpcx.Dial("127.0.0.1:50051") // 默认明文；TLS 用 grpcx.WithTLS
if err != nil {
    return err
}
defer c.Close()

var reply SayReply
err = c.Invoke(context.Background(), "/echo.Echo/Say", &SayRequest{Text: "hi"}, &reply)
switch {
case err == nil: // 成功
case grpcx.Is(err, grpcx.NotFound):
    // 业务状态：也能用 FromError 取出 *Status
}
```

泛型便利函数省掉手写出入参变量：

```go
reply, err := grpcx.Invoke[SayRequest, SayReply](ctx, c, "/echo.Echo/Say", &SayRequest{Text: "hi"})
```

## 3. 客户端 · 流式

```go
st, err := c.NewStream(ctx, "/echo.Echo/Feed")
if err != nil {
    return err
}
defer st.Close()

if err := st.SendMsg(&SayRequest{Text: "hi"}); err != nil { /* ... */ }
_ = st.CloseSend() // 半关闭：告诉服务端「我发完了」

for {
    var reply SayReply
    err := st.RecvMsg(&reply)
    if errors.Is(err, io.EOF) {
        break // 流正常结束
    }
    if err != nil {
        return err // 非 OK 状态时是 *Status
    }
    use(reply)
}

md := st.Trailer() // 流读完后可拿 trailer metadata
```

服务端侧用 `RegisterStream` 注册 `StreamHandler`，在处理器里通过 `ServerStream` 收发消息、`SetTrailer` 附加 trailer。

## 4. metadata / 超时

```go
// 每次调用附加 metadata
err := c.Invoke(ctx, "/echo.Echo/Say", req, &reply,
    grpcx.WithCallMetadata(grpcx.NewMetadata("x-token", "abc")),
    grpcx.WithCallTimeout(3*time.Second),
)

// 客户端默认 metadata（每个请求都带）
c, _ := grpcx.Dial(addr, grpcx.WithDefaultMetadata(grpcx.NewMetadata("x-app", "guis")))
```

`Metadata` 是 `map[string][]string`，提供 `NewMetadata` / `Add` / `Set` / `Get` / `GetAll` / `Del` / `Clone`，`-bin` 结尾的键自动按 base64 编解码。

## 5. 与官方 grpc-go 的差异

| 项 | grpcx | 官方 grpc-go |
| --- | --- | --- |
| 依赖 | 零第三方（标准库 HTTP/2） | 拉入一整套 gRPC 生态 |
| 默认序列化 | JSON（`JSONCodec`），可换 | protobuf |
| 代码生成 | 不需要：方法名是字符串 `/pkg.Svc/Method` | 需要 protoc 生成 stubs |
| 消息压缩 | 不支持（收到压缩消息返回 `ErrCompressed`） | 支持 gzip 等 |
| 反射 / 健康检查 / 负载均衡 | 未实现 | 有 |
| 单条消息上限 | 4 MiB（`MaxMessageSize`，可调） | 默认 4 MiB，可调 |

## 6. 主要 API

| 客户端 | 说明 |
| --- | --- |
| `grpcx.Dial` | 建客户端；选项 `WithTLS` / `WithInsecureSkipVerify` / `WithCodec` / `WithDialTimeout` / `WithDefaultMetadata` / `WithMaxMessageSize` |
| `Client.Invoke` / `grpcx.Invoke` | Unary 调用（后者是泛型便利函数） |
| `Client.NewStream` | 建流，返回 `Stream`（`SendMsg` / `RecvMsg` / `CloseSend` / `Header` / `Trailer` / `Context` / `Close`） |
| `Client.Codec` / `Client.Target` / `Client.Close` | 取 codec、目标地址、关闭连接 |

| 服务端 | 说明 |
| --- | --- |
| `grpcx.NewServer` | 建服务端；选项 `WithServerCodec` / `WithServerTLS` / `WithServerMaxMessageSize` / `WithUnaryInterceptor` |
| `Server.RegisterUnary` / `grpcx.RegisterUnary` | 注册 Unary 处理器（后者自动编解码） |
| `Server.RegisterStream` | 注册流式处理器 |
| `Server.Serve` / `ServeTLS` / `ListenAndServe` / `ListenAndServeTLS` / `Handler` / `ServeHTTP` / `Shutdown` / `Addr` | 运行与关闭 |

| 状态 | 说明 |
| --- | --- |
| `grpcx.Is` | 判断错误码，等价 `status.Code(err) == c` |
| `grpcx.Wrap` / `grpcx.FromError` / `grpcx.New` | 构造 / 提取 `*Status` |
| `grpcx.OK` / `Canceled` / `NotFound` / `InvalidArgument` / `Internal` / `Unavailable` … | 标准 gRPC 状态码 |

## 7. 注意事项

- **明文必须用 h2c（prior knowledge）**：服务端是裸 TCP 监听（`netx.ListenTCP` 或不带 TLS 的 `net.Listener`），客户端 `Dial` 默认就走 h2c；把它挂在普通 HTTP/1.1 服务器后面会握手失败。
- **方法名要完整**：形如 `/package.Service/Method`，服务端注册用同一个字符串。
- **`SendMsg` 单协程串行**：流式发送不要多个 goroutine 同时调用。
- **`RecvMsg` 返回 `io.EOF` 表示正常结束**，非 OK 状态返回 `*Status`，用 `grpcx.Is` 判别。
