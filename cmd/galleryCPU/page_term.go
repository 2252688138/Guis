// guis — galleryCPU：伪终端页（对标 cmd/gallery 的 term）
// VT/ANSI 终端：256 色文本 / 回看 / 行内颜色 / 内置命令。

package main

import (
	"strings"

	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// termLine 一行终端输出（前缀 + 文本 + 颜色槽）。
// 直接复用 softui CPU 终端组件的行类型，与 GPU 版行的语义色槽一一对应。
type termLine = softui.TermLine

// tl 构造一行终端输出（带键字段，避免外部类型匿名初始化）。
func tl(prompt, text string, col softui.TermColor) termLine {
	return termLine{Prompt: prompt, Text: text, Color: col}
}

// 终端页状态。
var (
	tFont  float32 = 12
	tState         = softui.TermState{
		Title: "bash — galleryCPU",
		Font:  12,
		Sel:   -1,
		Lines: []termLine{
			tl("$ ", "go run ./cmd/galleryCPU", softui.TermAccent),
			tl("", "galleryCPU: 14 个 CPU 绘制页面已就绪", softui.TermText),
			tl("", "  basic   form    list    media   layout  charts", softui.TermDim),
			tl("", "  anim    text    system  office  icons   code", softui.TermDim),
			tl("", "  net     term", softui.TermDim),
			tl("$ ", "surface.render 1200x800", softui.TermAccent),
			tl("", "raster 3.8ms  upload 0.9ms  dirty 24 rects", softui.TermOK),
			tl("$ ", "softui.widgets --count", softui.TermAccent),
			tl("", "按钮 8 / 输入 5 / 导航 7 / 浮层 6 / 图表 6 = 32", softui.TermText),
			tl("$ ", "cargo build --release", softui.TermAccent),
			tl("", "warning: unused variable: `tmp`", softui.TermWarn),
			tl("", "error: cannot find value `surf` in this scope", softui.TermErr),
		},
	}
)

// pageTerm 第 14 页：伪终端。
func (a *app) pageTerm(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("伪终端", "VT/ANSI 终端：256 色 / 真彩色 / 回看 / 选区复制 / 内置命令（CPU 逐行光栅）")

	// ---- 工具栏 ----
	row := g.row(126)
	in := cx.Card(row, "终端选项", "字号 / 配色 / 清屏 / 复制")
	cx.TextIn(ui.Rect(in.X, in.Y+4, 40, 18), "字号", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Slider("t.font", ui.Rect(in.X+44, in.Y+2, 150, 22), &tFont, 9, 20)
	if cx.Button("t.clear", ui.Rect(in.X+210, in.Y, 84, 30), "清屏", softui.Secondary) {
		tState.Lines = nil
		tState.Sel = -1
	}
	if cx.Button("t.copy", ui.Rect(in.X+302, in.Y, 84, 30), "复制", softui.Secondary) {
		a.toast, a.toastT = "已复制 "+fmtInt(len(tState.Lines))+" 行输出", 1.4
	}
	cx.TextIn(ui.Rect(in.X+400, in.Y+6, in.W-410, 18), "内置命令：help / clear / ls / echo", 11, 400, p.muted, ui.SurfaceAlignLeft)

	// ---- 终端 ----
	// 不再是「每帧拼字符串 + 只留最后 N 行」：交给 softui 的 CPU 终端组件，
	// 回看偏移 / 输入行光标 / 历史命令 / 选中行 / 输入法组字都由组件内部维护。
	row = g.row(400)
	in = cx.Card(row, "terminal — 120×32", "每行一个 Prompt + 文本，颜色按槽位取")
	tState.Font = tFont
	cx.Terminal("t.term", ui.Rect(in.X, in.Y, in.W, 288), &tState, func(cmd string) { a.termRun(cmd) })

	// ---- 说明 ----
	cols := g.cols(2, 110)
	in = cx.Card(cols[0], "回看与选区", "输出区可滚动回看，选中行高亮")
	cx.TextIn(ui.Rect(in.X, in.Y, in.W, 18), "终端内容超出一屏时向上滚动查看历史，点行选中。", 11, 400, p.inkSub, ui.SurfaceAlignLeft)
	cx.Kbd(ui.Rect(in.X, in.Y+28, in.W, 22), []string{"↑", "↓", "Ctrl", "C"})

	in = cx.Card(cols[1], "ANSI 颜色", "256 色与真彩色均按 RGB 直出")
	for i, col := range []string{"#d7deea", "#28c76f", "#ffab2e", "#ff5f5f", "#4c8dff", "#6d7d9c"} {
		r := ui.Rect(in.X+float32(i)*32, in.Y+4, 26, 26)
		cx.S.FillRoundRect(r, 6, col)
		cx.TextMid(ui.Rect(r.X, r.Y+30, 26, 14), fmtInt(i), 9, 400, p.muted)
	}

	g.end()
}

// termRun 执行一行输入（内置几个演示命令）。
func (a *app) termRun(cmd string) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return
	}
	tState.Lines = append(tState.Lines, tl("$ ", cmd, softui.TermAccent))
	switch cmd {
	case "help":
		tState.Lines = append(tState.Lines,
			tl("", "可用命令：help / clear / ls / echo <文本> / version", softui.TermText),
			tl("", "也可直接回车执行任意文本（演示用）", softui.TermDim),
		)
	case "clear":
		tState.Lines = nil
	case "ls":
		tState.Lines = append(tState.Lines, tl("", "cmd/galleryCPU  ui  internal/text  go.mod", softui.TermText))
	case "version":
		tState.Lines = append(tState.Lines, tl("", "galleryCPU v1.0 · ui.Surface + ui/softui", softui.TermOK))
	default:
		if strings.HasPrefix(cmd, "echo ") {
			tState.Lines = append(tState.Lines, tl("", strings.TrimPrefix(cmd, "echo "), softui.TermText))
		} else {
			tState.Lines = append(tState.Lines, tl("", "命令未找到："+cmd, softui.TermErr))
		}
	}
}
