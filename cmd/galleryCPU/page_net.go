// guis — galleryCPU：网络请求页（对标 cmd/gallery 的 net）
// 请求构造 / 真实 HTTP 调用 / 拦截器 / 超时重试 / 响应预览。
//
// 与其它页不同：这里的「发送」是真请求 —— 首次发送时在 127.0.0.1 随机端口起一个
// 演示服务（只监听本机回环、不出网），随后用 net/http 真实发起调用，把状态码、
// 耗时、响应体原样画到页面上（JSON 走与代码块同一套高亮管线）。

package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 网络页状态。
var (
	nURL     = "http://127.0.0.1/v1/items"
	nMethod  int
	nBody    string
	nTimeout float32 = 15
	nRetry   float32 = 2
	nVerbose bool

	nSent   int
	nBusy   bool
	nStatus int
	nMillis int
	nSize   int
	nErr    string
	nBodyTx string
)

// netResult 一次请求的结果（后台 goroutine 投递，UI 线程轮询）。
type netResult struct {
	status, millis, size int
	body, err            string
}

var netCh = make(chan netResult, 1)

// demoOnce / demoBase 本地演示服务（延迟启动，仅回环地址）。
var (
	demoOnce sync.Once
	demoBase string
)

// ensureDemo 启动本地演示服务，返回 base URL（失败返回空串）。
func ensureDemo() string {
	demoOnce.Do(func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/items", func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(28 * time.Millisecond) // 模拟网络耗时
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "{\n  \"code\": 0,\n  \"message\": \"ok\",\n  \"data\": {\n    \"total\": 128,\n    \"page\": 1,\n    \"items\": [\n      {\"id\": 1, \"name\": \"alpha\"},\n      {\"id\": 2, \"name\": \"beta\"}\n    ]\n  }\n}")
		})
		mux.HandleFunc("/v1/echo", func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, "{\n  \"method\": %q,\n  \"bytes\": %d,\n  \"echo\": %q\n}", r.Method, len(b), string(b))
		})
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return
		}
		demoBase = "http://" + ln.Addr().String()
		go func() { _ = http.Serve(ln, mux) }()
	})
	return demoBase
}

// netSend 发起一次真实请求（后台 goroutine，结果走 netCh）。
func (a *app) netSend() {
	base := ensureDemo()
	url := nURL
	// 占位地址自动换成真实演示服务地址。
	if base != "" && url == "http://127.0.0.1/v1/items" {
		url = base + "/v1/items"
		nURL = url
	}
	if base != "" && (url == "https://api.example.com/v1/items" || url == "") {
		url = base + "/v1/items"
		nURL = url
	}
	method := []string{"GET", "POST", "PUT", "DELETE"}[nMethod]
	timeout := time.Duration(float32(time.Second) * nTimeout)
	if timeout <= 0 {
		timeout = time.Second
	}
	nBusy = true
	nErr = ""
	go func() {
		cl := &http.Client{Timeout: timeout}
		var body io.Reader
		if nBody != "" && method != "GET" {
			body = stringReader(nBody)
		}
		req, err := http.NewRequest(method, url, body)
		if err != nil {
			netCh <- netResult{err: err.Error()}
			return
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("X-Demo", "galleryCPU")
		t0 := time.Now()
		resp, err := cl.Do(req)
		if err != nil {
			netCh <- netResult{millis: int(time.Since(t0).Milliseconds()), err: err.Error()}
			return
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		netCh <- netResult{status: resp.StatusCode, millis: int(time.Since(t0).Milliseconds()), size: len(b), body: string(b)}
	}()
}

// netPoll 每帧取一次结果（无结果立刻返回）。
func (a *app) netPoll() {
	select {
	case r := <-netCh:
		nBusy = false
		nStatus, nMillis, nSize = r.status, r.millis, r.size
		nErr, nBodyTx = r.err, r.body
		nSent++
		a.forceDraw = true
		a.wake()
	default:
	}
}

// jsonLines 把响应体切成代码行（缩进 2 空格，含引号的行按字符串着色）。
func jsonLines(s string) []codeLine {
	var out []codeLine
	for _, ln := range splitLines(s) {
		if trimSpaces(ln) == "" {
			continue
		}
		indent := 0
		for indent < len(ln)/2 && ln[indent*2] == ' ' {
			indent++
		}
		kind := cText
		t := trimSpaces(ln)
		if containsRune(t, '"') {
			kind = cStr
		}
		out = append(out, codeLine{indent, t, kind})
	}
	return out
}

// splitLines 按 \n 切行。
func splitLines(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == '\n' {
			out = append(out, cur)
			cur = ""
			continue
		}
		if r == '\r' {
			continue
		}
		cur += string(r)
	}
	out = append(out, cur)
	return out
}

// trimSpaces 去掉首尾空格 / tab。
func trimSpaces(s string) string {
	i, j := 0, len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t') {
		j--
	}
	return s[i:j]
}

// containsRune 是否含指定字符。
func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}

// stringReader 避免额外 import strings（只需一个 Reader）。
func stringReader(s string) io.Reader { return &strReader{s: s} }

type strReader struct {
	s string
	i int
}

func (r *strReader) Read(p []byte) (int, error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.i:])
	r.i += n
	return n, nil
}

// pageNet 第 13 页：网络请求。
func (a *app) pageNet(p pal, c ui.RectF) {
	a.netPoll()
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("网络请求", "类 axios 客户端：实例配置 / 拦截器 / 超时取消 / 重试 / 进度 / 统一错误（发送会真实调用本地演示服务）")

	// ---- 请求构造 ----
	cols := g.cols(2, 300)
	in := cx.Card(cols[0], "请求", "方法 / URL / 请求体 / 发送")
	cx.Dropdown("n.method", ui.Rect(in.X, in.Y, 120, 52), "方法", []string{"GET", "POST", "PUT", "DELETE"}, &nMethod)
	cx.TextBox("n.url", ui.Rect(in.X+132, in.Y, in.W-132, 52), "URL", &nURL, "http://127.0.0.1:…/v1/items")
	cx.TextArea("n.body", ui.Rect(in.X, in.Y+64, in.W, 96), &nBody, "{\n  \"name\": \"demo\"\n}")
	if nBusy {
		cx.Spinner(ui.Rect(in.X, in.Y+172, 28, 28), p.accent)
		cx.TextIn(ui.Rect(in.X+36, in.Y+177, 120, 18), "请求中…", 11, 400, p.muted, ui.SurfaceAlignLeft)
	} else {
		if cx.Button("n.send", ui.Rect(in.X, in.Y+170, 96, 32), "发送", softui.Primary) {
			a.netSend()
		}
		if cx.Button("n.demo", ui.Rect(in.X+106, in.Y+170, 96, 32), "演示地址", softui.Secondary) {
			if base := ensureDemo(); base != "" {
				nURL = base + "/v1/items"
			}
		}
	}
	cx.TextIn(ui.Rect(in.X+212, in.Y+178, in.W-216, 18), "已发送 "+fmtInt(nSent)+" 次 · 仅监听本机回环", 11, 400, p.muted, ui.SurfaceAlignLeft)

	// ---- 实例配置 ----
	in = cx.Card(cols[1], "实例配置", "超时 / 重试 / 详细日志")
	cx.TextIn(ui.Rect(in.X, in.Y+2, 90, 18), "超时 "+fmtInt(int(nTimeout))+"s", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Slider("n.timeout", ui.Rect(in.X, in.Y+22, in.W, 22), &nTimeout, 1, 60)
	cx.TextIn(ui.Rect(in.X, in.Y+52, 90, 18), "重试 "+fmtInt(int(nRetry))+" 次", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Stepper("n.retry", ui.Rect(in.X, in.Y+74, 140, 30), &nRetry, 0, 5, 1, "次")
	cx.SwitchRow("n.log", "详细日志", "打印请求 / 响应头", ui.Rect(in.X, in.Y+112, in.W, 46), &nVerbose)
	cx.Alert("n.tip", ui.Rect(in.X, in.Y+166, in.W, 52), "真实调用", "首次发送会在 127.0.0.1 随机端口起演示服务，全程不出网。", softui.AlertInfo)

	// ---- 响应预览 ----
	row := g.row(280)
	in = cx.Card(row, "响应预览", "状态码 / 耗时 / 大小 / JSON 高亮（与代码块同一套文本管线）")
	switch {
	case nBusy:
		cx.SkeletonBlock(ui.Rect(in.X, in.Y, minF(in.W, 520), 120))
	case nErr != "":
		cx.Empty(ui.Rect(in.X, in.Y, in.W, 170), "✕", "请求失败", nErr)
	case nStatus == 0:
		cx.Empty(ui.Rect(in.X, in.Y, in.W, 170), "⇅", "还没有请求", "点「发送」真实调用本地演示服务")
	default:
		ok := nStatus >= 200 && nStatus < 300
		codeCol := p.ok
		if !ok {
			codeCol = p.danger
		}
		cards := []struct {
			k, v, c string
		}{
			{"status", fmtInt(nStatus) + " " + http.StatusText(nStatus), codeCol},
			{"time", fmtInt(nMillis) + " ms", p.inkSub},
			{"size", fmtInt(nSize) + " B", p.inkSub},
		}
		for i, it := range cards {
			x := in.X + float32(i)*140
			cx.S.FillRoundRect(ui.Rect(x, in.Y, 130, 40), 8, fx(p.card, 0.9))
			cx.TextIn(ui.Rect(x+10, in.Y+4, 110, 14), it.k, 10, 400, p.muted, ui.SurfaceAlignLeft)
			cx.TextIn(ui.Rect(x+10, in.Y+20, 110, 16), it.v, 12, 600, it.c, ui.SurfaceAlignLeft)
		}
		a.codeLines(p, ui.Rect(in.X, in.Y+52, minF(in.W, 560), 176), jsonLines(nBodyTx), 0)
	}

	// ---- 拦截器 ----
	cols = g.cols(2, 150)
	in = cx.Card(cols[0], "请求拦截器", "请求前统一加工：鉴权 / 签名 / 埋点")
	for i, it := range []string{"注入 Authorization", "计算签名 X-Sign", "记录开始时间"} {
		y := in.Y + float32(i)*30
		cx.S.FillCircle(in.X+6, y+9, 4, p.accent)
		cx.TextIn(ui.Rect(in.X+18, y, in.W-24, 18), it, 11, 400, p.inkSub, ui.SurfaceAlignLeft)
	}

	in = cx.Card(cols[1], "响应拦截器", "响应后统一处理：脱壳 / 错误归一 / 重试")
	for i, it := range []string{"解包 data 字段", "统一错误码映射", "5xx 自动重试（本次 " + fmtInt(int(nRetry)) + " 次）"} {
		y := in.Y + float32(i)*30
		cx.S.FillCircle(in.X+6, y+9, 4, p.accent2)
		cx.TextIn(ui.Rect(in.X+18, y, in.W-24, 18), it, 11, 400, p.inkSub, ui.SurfaceAlignLeft)
	}

	g.end()
}
