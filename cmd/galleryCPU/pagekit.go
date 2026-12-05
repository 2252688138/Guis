// guis — galleryCPU：页面分派 + 纵向滚动 + 页面布局器
// 本文件属于 main 包，与 main.go / soft.go / page_*.go 一起构成 galleryCPU 示例。
//
// 十四个分类页与 cmd/gallery 一一对应：同一个 ID、同一个标题、同一批组件。
// 区别只在绘制：那边的控件是节点树交给 GPU 合成，这边全部由 ui.Surface 逐像素
// 光栅，控件本身来自 ui/softui（框架内置的 CPU 组件库）。

package main

import (
	"os"
	"strings"

	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// caseArg 解析 --case <id> / --case=<id> 启动参数。
func caseArg() string {
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--case" && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(args[i], "--case=") {
			return strings.TrimPrefix(args[i], "--case=")
		}
	}
	return ""
}

// caseIndex 按 ID 查页面下标，找不到返回 -1。
func caseIndex(id string) int {
	for i, it := range navItems {
		if it.ID == id {
			return i
		}
	}
	return -1
}

// minF / maxF 浮点取小 / 取大。
func minF(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// pageContentH 当前页内容总高（滚轮夹取与滚动条共用）。
var pageContentH float32

// pageDraw 按 navItems 的 ID 分派到具体页面，并在页末结算滚动。
func (a *app) pageDraw(p pal, c ui.RectF) {
	if a.page < 0 || a.page >= len(navItems) {
		a.page = 0
	}
	pageContentH = 0
	switch navItems[a.page].ID {
	case "basic":
		a.pageBasic(p, c)
	case "form":
		a.pageForm(p, c)
	case "list":
		a.pageList(p, c)
	case "media":
		a.pageMedia(p, c)
	case "layout":
		a.pageLayout(p, c)
	case "charts":
		a.pageCharts(p, c)
	case "anim":
		a.pageAnim(p, c)
	case "text":
		a.pageText(p, c)
	case "system":
		a.pageSystem(p, c)
	case "office":
		a.pageOffice(p, c)
	case "icons":
		a.pageIcons(p, c)
	case "code":
		a.pageCode(p, c)
	case "net":
		a.pageNet(p, c)
	case "term":
		a.pageTerm(p, c)
	}
	// 页面变短（切页 / 窗口变大）时把滚动位置夹回合法区间。
	max := pageContentH - c.H
	if max < 0 {
		max = 0
	}
	if a.scrollY > max {
		a.scrollY = max
	}
	if a.scrollY < 0 {
		a.scrollY = 0
	}
	a.drawPageScroll(p, c)
}

// wheelScroll 滚轮：内容区纵向滚动（dy 为轮转向，向上为正）。
//
// 只改「目标偏移」，实际位移交给 stepScroll 逐帧缓动：触控板一秒能发几十上百个
// 滚轮事件，直接改 scrollY 再整幅重绘会把 UI 线程钉死在光栅里（一跳一跳）。
func (a *app) wheelScroll(dy float32) {
	max := pageContentH - a.body.H
	if max < 0 {
		max = 0
	}
	a.scrollTarget = clampF(a.scrollTarget-dy*56, 0, max)
	if !a.scrollEase && a.scrollTarget != a.scrollY {
		a.scrollEase = true
	}
	a.dirty = true
	a.wake()
}

// drawPageScroll 右侧滚动条（内容不超过一屏时不画）。
// 支持悬停高亮、拖动滑块、点击轨道翻屏；拖动时内容直接跟手（不走缓动）。
func (a *app) drawPageScroll(p pal, c ui.RectF) {
	max := pageContentH - c.H
	if max <= 0 {
		a.scrollTrack, a.scrollThumb, a.scrollMax = ui.RectF{}, ui.RectF{}, 0
		return
	}
	track := ui.Rect(c.X+c.W-10, c.Y+8, 8, c.H-16)
	hh := track.H * clampF(c.H/pageContentH, 0.06, 1)
	if hh < 28 {
		hh = 28
	}
	if hh > track.H {
		hh = track.H
	}
	top := track.Y + (track.H-hh)*(a.scrollY/max)
	thumb := ui.Rect(track.X, top, track.W, hh)
	a.scrollTrack, a.scrollMax = track, max

	// 命中 + 悬停：拖动中恒为热态（归 a.area 处理，滚轮 / 点击都靠它登记）
	hot := a.area("scroll.page", track)
	if a.scrollDrag {
		hot = true
		top = clampF(a.dragY-a.scrollGrab, track.Y, track.Y+track.H-hh)
		thumb.Y = top
		off := (top - track.Y) / (track.H - hh) * max
		if off != a.scrollY {
			a.scrollY, a.scrollTarget = off, off
			a.scrollEase = false
		}
	}
	a.scrollThumb = thumb

	if hot || a.scrollDrag {
		a.surf.FillRoundRect(track, track.W/2, fx(p.muted, 0.16))
	}
	col := fx(p.accent, 0.55)
	if hot || a.scrollDrag {
		col = fx(p.accent, 0.95)
	}
	a.surf.FillRoundRect(thumb, thumb.W/2, col)
}

// ---------------- 页面布局器 ----------------

// pg 纵向流式布局器：页面从上到下逐块摆放，坐标已是屏幕坐标（含滚动偏移）。
type pg struct {
	a   *app
	p   pal
	v   ui.RectF // 视口
	x   float32  // 内容左边缘
	w   float32  // 内容宽度
	y   float32  // 当前光标（屏幕坐标）
	gap float32  // 块间距
}

// newPG 创建布局器（左右各留 22 内边距，右侧让出滚动条）。
func (a *app) newPG(p pal, c ui.RectF) *pg {
	const pad float32 = 22
	return &pg{a: a, p: p, v: c, x: c.X + pad, w: c.W - 2*pad - 10, y: c.Y + pad - a.scrollY, gap: 14}
}

// row 取一整行（高 h），光标下移 h+gap。
func (g *pg) row(h float32) ui.RectF {
	r := ui.Rect(g.x, g.y, g.w, h)
	g.y += h + g.gap
	return r
}

// cols 把一行切成 n 等列（列间留 gap 宽度），光标下移 h+gap。
func (g *pg) cols(n int, h float32) []ui.RectF {
	out := make([]ui.RectF, n)
	n32 := float32(n)
	cw := (g.w - g.gap*(n32-1)) / n32
	for i := 0; i < n; i++ {
		out[i] = ui.Rect(g.x+float32(i)*(cw+g.gap), g.y, cw, h)
	}
	g.y += h + g.gap
	return out
}

// skip 只下移光标（画分组标题等）。
func (g *pg) skip(h float32) { g.y += h }

// end 结算内容高（供滚动与滚动条使用）。
func (g *pg) end() {
	pageContentH = g.y + g.a.scrollY - g.v.Y + 8
}

// ---------------- 页面公共部件 ----------------

// head 页面顶部标题 + 说明（与 cmd/gallery 每页的 pageHead 对应）。
func (g *pg) head(title, sub string) {
	g.a.txt(g.x, g.y, title, 17, 700, g.p.ink)
	g.a.txt(g.x, g.y+24, sub, 11.5, 400, g.p.muted)
	g.y += 52 + g.gap
}

// softFrame 打开 softui 帧（每页一次），返回上下文。
func (a *app) softFrame(p pal) *softui.Ctx {
	cx := a.softCtx(p)
	cx.BeginFrame(1.0 / 30)
	return cx
}

// secTitle 分组小标题（左侧竖色条 + 文字）。
func (a *app) secTitle(p pal, x, y float32, text string) {
	a.surf.FillRoundRect(ui.Rect(x, y+2, 3, 13), 1.5, p.accent)
	a.txt(x+10, y, text, 12.5, 600, p.ink)
}

// kvRows 两列键值行（标签左、值右），返回占用高度。
func (a *app) kvRows(p pal, r ui.RectF, rows [][2]string) float32 {
	y := r.Y
	for i, kv := range rows {
		if i > 0 {
			a.surf.FillRect(ui.Rect(r.X, y, r.W, 1), fx(p.border, 0.55))
		}
		a.txt(r.X+2, y+8, kv[0], 11.5, 400, p.muted)
		a.txtRight(ui.Rect(r.X, y+8, r.W-2, 16), kv[1], 11.5, 500, p.inkSub)
		y += 30
	}
	return y - r.Y
}
