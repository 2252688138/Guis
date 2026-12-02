<!-- group: 系统能力 -->
# 网络传输 · github.com/2252688138/Guis/netx（TCP 分帧 / UDP 收发）

`github.com/2252688138/Guis/netx` 是框架的裸传输层：补上 `httpc`（只做 HTTP）与 `netplay`（面向联机同步）之间的空缺，把「TCP 上一条消息一条消息地收发」和「UDP 单包收发」这两件小事做得不用再自己拼包。

只依赖标准库，可以脱离 `ui` 单独使用。

```go
import "github.com/2252688138/Guis/netx"
```

## 1. 它解决什么问题

| 自己手写 TCP 的问题 | netx 的做法 |
| --- | --- |
| 粘包 / 半包要自己算长度、拼缓冲 | 长度前缀自动分帧：4 字节大端长度 + 消息体，`Recv` 一次拿到完整一条消息 |
| 多协程发送会交错写坏帧 | `Send` 内部加锁，可并发调用 |
| 超时、deadline 到处传 | `SetDeadline` / `SetReadDeadline` / `SetWriteDeadline` 直接透传 |
| UDP 要自己管来源地址 | 监听式 `UDPListener` 的 `Recv` 直接带来源地址，`SendTo` 按地址回发 |

## 2. TCP · 服务端

```go
ln, err := netx.ListenTCP(":9000")
if err != nil {
    return err
}
defer ln.Close()

for {
    conn, err := ln.Accept() // 带超时用 AcceptWithTimeout
    if err != nil {
        return err
    }
    go func(c *netx.TCPConn) {
        defer c.Close()
        for {
            msg, err := c.Recv() // 一条完整消息
            if err != nil {
                return
            }
            _ = c.Send(append([]byte("echo:"), msg...))
        }
    }(conn)
}
```

## 3. TCP · 客户端

```go
c, err := netx.DialTCP("127.0.0.1:9000", 5*time.Second) // 或 DialTCPContext(ctx, addr)
if err != nil {
    return err
}
defer c.Close()

if err := c.SendJSON(map[string]string{"hello": "guis"}); err != nil { /* ... */ }
var reply map[string]string
if err := c.RecvJSON(&reply); err != nil { /* ... */ }
```

已有 `net.Conn` / `net.Listener` 时用 `NewTCPConn` / `ListenTCPConn` 包一层即可复用分帧能力（例如把 netx 挂到 `tls.Server` 或自己 bind 好的 socket 上）。

## 4. UDP · 连接式

```go
uc, err := netx.DialUDP("127.0.0.1:9001", 3*time.Second)
if err != nil {
    return err
}
defer uc.Close()

_ = uc.SendString("ping")
b, err := uc.Recv() // 一个数据报 = 一条消息
```

UDP 没有握手，`DialUDP` 只做地址解析与本地套接字创建，对端不在线也不会失败。

## 5. UDP · 监听式（多客户端）

```go
ul, err := netx.ListenUDP(":9001")
if err != nil {
    return err
}
defer ul.Close()

// 自己循环收：
for {
    p, err := ul.Recv() // p.Data 报文内容，p.Addr 来源地址
    if err != nil {
        return err
    }
    _ = ul.SendTo(append([]byte("echo:"), p.Data...), p.Addr)
}

// 或交给内置循环（每个包一个 goroutine）：
err = ul.Serve(func(p netx.Packet) {
    _ = ul.SendTo(p.Data, p.Addr)
})
```

`Serve` 的内部循环与 `Recv` 二选一，不要同时用。

## 6. 局域网地址

```go
ip, err := netx.LocalIPv4() // 第一个非回环、非 169.254/16 的 IPv4
if err == nil {
    fmt.Println("监听地址：", ip+":9000")
}
```

## 7. 主要 API

| TCP | 说明 |
| --- | --- |
| `netx.ListenTCP` / `netx.ListenTCPConn` | 监听并返回 `TCPListener`（`Accept` / `AcceptWithTimeout` / `Listener` / `Close`） |
| `netx.DialTCP` / `netx.DialTCPContext` | 拨号并返回分帧的 `TCPConn` |
| `netx.NewTCPConn` | 包装已有 `net.Conn` |
| `TCPConn.Send` / `SendString` / `SendJSON` | 发送一条消息（帧自动加长度前缀） |
| `TCPConn.Recv` / `RecvString` / `RecvJSON` | 接收一条完整消息 |
| `TCPConn.SetMaxFrameSize` | 调整入站帧上限（默认 `MaxFrameSize` = 4 MiB） |

| UDP | 说明 |
| --- | --- |
| `netx.ListenUDP` / `netx.NewUDPListener` | 监听式收发（`Recv` 带地址、`SendTo` / `SendToAddr` / `SendJSONTo`、`Serve`、`SetMaxDatagram`） |
| `netx.DialUDP` / `netx.NewUDPConn` | 连接式收发（`Send` / `Recv` 及各自的 String / JSON 变体） |
| `netx.Packet` | 收到的报文与来源地址，`String` 便于日志 |
| `netx.MaxDatagramSize` | UDP 单包上限 65507 字节 |

## 8. 注意事项

- **帧上限**：TCP 入站单帧默认 4 MiB（`MaxFrameSize`），超限返回 `ErrFrameTooLarge`；需要更大的消息请提高上限或改用分片协议。
- **UDP 不是可靠传输**：丢包、乱序、重复都是常态，单包上限 65507 字节，局域网里上千字节更稳妥；要可靠有序请用 TCP 或 `netplay`。
- **`Recv` 约定单协程调用**：同一条连接上多个 goroutine 同时 `Recv` 会把消息随机分给不同的读取者（`Send` 才是并发安全的）。
- **关闭后**：`Send` / `Recv` 返回 `ErrClosed`，零值或已关闭的连接返回 `ErrConnNil`。
