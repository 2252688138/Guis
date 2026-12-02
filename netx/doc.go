// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

// Package netx 提供 TCP / UDP 的轻量网络封装，补齐框架里 httpc（只做 HTTP）
// 与 netplay（面向联机同步）之外的基础传输能力。
//
// 能力一览：
//   - TCP：长度前缀自动分帧（4 字节大端），一条消息一次 Send/Recv，不必自己拼包；
//   - UDP：连接式 Dial（Send/Recv）与监听式 ListenUDP（Recv 带来源地址、SendTo 回发），
//     内置 Serve 循环与多客户端分发；
//   - 通用：超时（拨号 / 读写 deadline）、并发安全发送、JSON 便捷收发、LocalIPv4 局域网地址探测。
//
// 本包只依赖标准库，可脱离 ui 单独使用。
//
// # 快速上手
//
// TCP 服务端：
//
//	ln, err := netx.ListenTCP(":9000")
//	defer ln.Close()
//	for {
//		conn, err := ln.Accept()
//		if err != nil { return }
//		go func(c *netx.TCPConn) {
//			defer c.Close()
//			for {
//				msg, err := c.Recv()
//				if err != nil { return }
//				_ = c.Send(append([]byte("echo:"), msg...))
//			}
//		}(conn)
//	}
//
// TCP 客户端：
//
//	c, err := netx.DialTCP("127.0.0.1:9000", 5*time.Second)
//	defer c.Close()
//	if err := c.SendJSON(map[string]string{"hello": "guis"}); err != nil { ... }
//	var reply map[string]string
//	if err := c.RecvJSON(&reply); err != nil { ... }
//
// UDP 服务端（一个包一条消息，需大消息请用 TCP 或自行分片）：
//
// tul, err := netx.ListenUDP(":9001")
//
//	defer tul.Close()
//	err = tul.Serve(func(p netx.Packet) {
//		_ = tul.SendTo(p.Data, p.Addr) // echo
//	})
//
// UDP 客户端：
//
//	uc, err := netx.DialUDP("127.0.0.1:9001", 3*time.Second)
//	defer uc.Close()
//	_ = uc.Send([]byte("ping"))
//	b, err := uc.Recv()
package netx
