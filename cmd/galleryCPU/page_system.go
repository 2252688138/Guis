// guis — galleryCPU：系统操作页（对标 cmd/gallery 的 system）
// 系统信息 / 剪贴板 / 热键 / 任务栏 / 窗口特效（WebView 为占位说明）。

package main

import (
	"runtime"

	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 系统页状态。
var (
	sysTab    int
	sysClip   string
	sysHotkey bool = true
	sysTop    bool
	sysGlass  bool = true
	sysAero   int
)

// pageSystem 第 9 页：系统操作。
func (a *app) pageSystem(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("系统操作", "系统信息 / 剪贴板 / 热键 / 任务栏 / 窗口特效 / WebView（界面骨架，CPU 绘制）")

	row := g.row(38)
	cx.Tabs("s.tabs", ui.Rect(row.X, row.Y, 400, 32), []string{"系统信息", "剪贴板与热键", "窗口特效"}, &sysTab)

	switch sysTab {
	case 0:
		cols := g.cols(2, 230)
		in := cx.Card(cols[0], "运行环境", "CPU 绘制管线的实际参数")
		cx.KV(ui.Rect(in.X, in.Y, in.W, 150), [][2]string{
			{"操作系统", runtime.GOOS},
			{"架构", runtime.GOARCH},
			{"Go 版本", runtime.Version()},
			{"逻辑尺寸", fmtInt(int(a.w)) + " × " + fmtInt(int(a.h))},
			{"绘制后端", "ui.Surface（CPU 光栅）"},
		})

		in = cx.Card(cols[1], "实时指标", "每秒采样一次，静止不重绘")
		r1 := ui.Rect(in.X, in.Y, 86, 86)
		cx.ProgressRing(r1.X+43, r1.Y+43, 34, 9, clampF(a.fps/60, 0, 1), p.accent)
		cx.TextMid(r1, fmtInt(int(a.fps)), 16, 600, p.ink)
		cx.TextIn(ui.Rect(in.X+100, in.Y+8, in.W-104, 18), "帧率上限 30fps，交互时才重画", 11, 400, p.inkSub, ui.SurfaceAlignLeft)
		cpu := clampF(a.rastMS/16, 0, 1)
		cx.TextIn(ui.Rect(in.X+100, in.Y+32, in.W-104, 16), "本帧光栅耗时 "+fmtInt(int(a.rastMS*100)/100)+" ms", 10.5, 400, p.muted, ui.SurfaceAlignLeft)
		cx.Progress(ui.Rect(in.X+100, in.Y+56, minF(in.W-110, 240), 8), cpu, p.ok, false)
		cx.TextIn(ui.Rect(in.X+100, in.Y+72, in.W-104, 16), "占 16ms 预算的 "+fmtInt(int(cpu*100))+"%", 10.5, 400, p.muted, ui.SurfaceAlignLeft)

		// 系统能力列表
		row = g.row(170)
		in = cx.Card(row, "系统级能力", "这些能力来自框架的 ui 包（文件 / 托盘 / 热键 / 播放器）")
		caps := [][2]string{{"文件拖入拖出", "OnDrop"}, {"剪贴板读写", "Clipboard"}, {"全局热键", "Hotkey"}, {"托盘图标", "Tray"}, {"任务栏进度", "Taskbar"}, {"窗口特效", "Blur / Acrylic"}}
		for i, cp := range caps {
			y := in.Y + float32(i/3)*44
			x := in.X + float32(i%3)*(in.W/3)
			r := ui.Rect(x, y, in.W/3-10, 36)
			cx.S.FillRoundRect(r, 8, fx(p.accent, 0.10))
			cx.TextIn(ui.Rect(r.X+10, r.Y, r.W-16, 36), cp[0], 11, 600, p.ink, ui.SurfaceAlignLeft)
			cx.TextIn(ui.Rect(r.X+10, r.Y, r.W-16, 36), cp[1], 10, 400, p.muted, ui.SurfaceAlignRight)
		}

	case 1:
		cols := g.cols(2, 240)
		in := cx.Card(cols[0], "剪贴板", "读写系统剪贴板（Ctrl+V 粘贴到下方输入框）")
		cx.TextIn(ui.Rect(in.X, in.Y, in.W, 18), "当前内容", 11, 400, p.muted, ui.SurfaceAlignLeft)
		cx.TextArea("s.clip", ui.Rect(in.X, in.Y+22, in.W, 96), &sysClip, "从系统剪贴板粘贴到此处…")
		if cx.Button("s.copy", ui.Rect(in.X, in.Y+130, 100, 32), "复制内容", softui.Primary) {
			if ui.ClipboardSetText(sysClip) {
				a.toast, a.toastT = "已写入系统剪贴板", 1.4
			} else {
				a.toast, a.toastT = "剪贴板写入失败", 1.4
			}
		}
		if cx.Button("s.paste", ui.Rect(in.X+110, in.Y+130, 100, 32), "读取剪贴板", softui.Secondary) {
			if s := ui.ClipboardText(); s != "" {
				sysClip = s
				a.toast, a.toastT = "已读取系统剪贴板", 1.2
			} else {
				a.toast, a.toastT = "剪贴板为空或不可读", 1.4
			}
		}

		in = cx.Card(cols[1], "全局热键", "窗口失焦时也能收到的组合键")
		cx.SwitchRow("s.hot", "启用全局热键", "Ctrl+Shift+G 呼出面板", ui.Rect(in.X, in.Y+2, in.W, 46), &sysHotkey)
		cx.SwitchRow("s.top", "窗口置顶", "置顶后始终在其他窗口之上", ui.Rect(in.X, in.Y+54, in.W, 46), &sysTop)
		cx.TextIn(ui.Rect(in.X, in.Y+112, in.W, 18), "已注册热键", 11, 400, p.muted, ui.SurfaceAlignLeft)
		cx.Kbd(ui.Rect(in.X, in.Y+134, in.W, 22), []string{"Ctrl", "Shift", "G"})
		cx.Kbd(ui.Rect(in.X, in.Y+162, in.W, 22), []string{"F5", "刷新"})

	case 2:
		cols := g.cols(2, 220)
		in := cx.Card(cols[0], "窗口特效", "毛玻璃 / 圆角 / 阴影均由 CPU 不透明度叠加模拟")
		cx.SwitchRow("s.glass", "毛玻璃背景", "半透明底色 + 模糊边缘", ui.Rect(in.X, in.Y+2, in.W, 46), &sysGlass)
		cx.Segmented("s.aero", ui.Rect(in.X, in.Y+58, minF(in.W, 280), 30), []string{"无", "琢磨", "亚克力"}, &sysAero)
		// 特效预览
		prev := ui.Rect(in.X, in.Y+100, in.W, 84)
		cx.S.FillRoundRectGrad(prev, 10, ui.LinearGradient(prev.X, prev.Y, prev.X+prev.W, prev.Y+prev.H,
			ui.Stop(0, p.accent), ui.Stop(1, p.accent2)))
		if sysGlass {
			cx.S.FillRoundRect(ui.Rect(prev.X+20, prev.Y+20, prev.W-40, prev.H-40), 8, "rgba(255,255,255,0.18)")
		}
		cx.TextMid(prev, "特效预览", 12, 600, "#ffffff")

		in = cx.Card(cols[1], "WebView（占位）", "GPU 版里是子窗口嵌入；CPU 版只画界面骸架")
		web := ui.Rect(in.X, in.Y, in.W, 150)
		cx.S.FillRoundRect(web, 8, fx(p.bg, 0.7))
		cx.S.StrokeRoundRect(web, 8, 1, p.border)
		cx.S.FillRect(ui.Rect(web.X, web.Y, web.W, 26), fx(p.border, 0.35))
		cx.S.FillCircle(web.X+14, web.Y+13, 4, p.danger)
		cx.S.FillCircle(web.X+28, web.Y+13, 4, p.warn)
		cx.S.FillCircle(web.X+42, web.Y+13, 4, p.ok)
		cx.TextIn(ui.Rect(web.X+58, web.Y, web.W-70, 26), "https://localhost:8080", 10.5, 400, p.muted, ui.SurfaceAlignLeft)
		cx.Empty(ui.Rect(web.X, web.Y+26, web.W, web.H-26), "◈", "WebView 需要 GPU 子窗口", "真实网页由 WebView2 / WKWebView 渲染")
	}

	g.end()
}
