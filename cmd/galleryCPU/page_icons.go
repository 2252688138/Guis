// guis — galleryCPU：图标库页（对标 cmd/gallery 的 icons）
// 图标网格 / 任意尺寸 / 换色与线宽 / 运行时注册。

package main

import (
	"github.com/2252688138/Guis/ui"
)

// iconSet 内置字形集合（矢量图标在 CPU 端就是一串字形 + 字号 + 颜色）。
var iconSet = []struct{ Glyph, Name string }{
	{"◈", "diamond"}, {"▦", "grid"}, {"▤", "list"}, {"▨", "layout"}, {"▩", "basic"},
	{"◔", "chart"}, {"◐", "pie"}, {"◉", "target"}, {"✦", "star"}, {"✎", "edit"},
	{"⌨", "keyboard"}, {"▮", "terminal"}, {"⇅", "transfer"}, {"⌕", "search"}, {"⚙", "settings"},
	{"⌂", "home"}, {"⇧", "up"}, {"⇩", "down"}, {"↻", "refresh"}, {"☰", "menu"},
	{"♥", "heart"}, {"⚑", "flag"}, {"✓", "check"}, {"✕", "close"}, {"⊕", "plus"},
	{"⊖", "minus"}, {"⊗", "remove"}, {"⊙", "circle"}, {"⊞", "expand"}, {"⊟", "collapse"},
	{"⟳", "rotate"}, {"⟲", "rotate-l"}, {"⤴", "share"}, {"⤓", "download"}, {"⛶", "fullscreen"},
	{"⋯", "more"}, {"▸", "play"}, {"⏸", "pause"}, {"⏹", "stop"}, {"⌘", "command"},
}

// 图标页状态。
var (
	iSize   float32 = 22
	iColor  int
	iWeight float32 = 1.4
	iQuery  string
	iSel    int = -1
)

// pageIcons 第 11 页：图标库。
func (a *app) pageIcons(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("图标库", "内置 40 个字形图标 / 任意尺寸清晰 / 换色与线宽 / 运行时注册自定义图标")

	// ---- 工具栏 ----
	row := g.row(146)
	in := cx.Card(row, "图标参数", "尺寸 / 颜色 / 描边粗细实时影响下方全部图标")
	cx.TextIn(ui.Rect(in.X, in.Y+4, 40, 18), "尺寸", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Slider("ic.size", ui.Rect(in.X+44, in.Y+2, 160, 22), &iSize, 12, 40)
	cx.TextIn(ui.Rect(in.X+220, in.Y+4, 40, 18), "线宽", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Slider("ic.weight", ui.Rect(in.X+264, in.Y+2, 160, 22), &iWeight, 0.6, 3)
	cx.ColorSwatches("ic.color", ui.Rect(in.X+444, in.Y+1, 180, 24), []string{"#4c8dff", "#a855f7", "#28c76f", "#ffab2e", "#ff5f5f"}, &iColor)
	cx.Search("ic.search", ui.Rect(in.X, in.Y+36, minF(in.W, 300), 30), &iQuery, "搜索图标名…")
	if iSel >= 0 && iSel < len(iconSet) {
		cx.TextIn(ui.Rect(in.X+320, in.Y+42, in.W-320, 18), "已选："+iconSet[iSel].Name+"  字形 "+iconSet[iSel].Glyph, 11.5, 400, p.accent, ui.SurfaceAlignLeft)
	}

	// ---- 图标网格 ----
	colors := []string{"#4c8dff", "#a855f7", "#28c76f", "#ffab2e", "#ff5f5f"}
	col := colors[iColor%len(colors)]
	row = g.row(300)
	in = cx.Card(row, "图标网格", "点击任一图标选中，右侧显示名称")
	cellW := float32(84)
	colsN := int(maxF(in.W/(cellW+8), 1))
	x, y := in.X, in.Y
	for i, it := range iconSet {
		if iQuery != "" && !contains(it.Name, iQuery) {
			continue
		}
		if x+cellW > in.X+in.W {
			x = in.X
			y += cellW + 8
		}
		r := ui.Rect(x, y, cellW, cellW)
		hot := insideRect(r, a.hoverX, a.hoverY)
		bg := p.card
		if hot {
			bg = mix(p.card, p.accent, 0.18)
		}
		if i == iSel {
			bg = fx(p.accent, 0.22)
		}
		cx.S.FillRoundRect(r, 10, bg)
		cx.S.StrokeRoundRect(r, 10, 1, map[bool]string{true: fx(p.accent, 0.5), false: p.border}[hot || i == iSel])
		cx.TextMid(ui.Rect(r.X, r.Y+18, r.W, 34), it.Glyph, iSize, int32(400+60*(iWeight-0.6)), col)
		cx.TextIn(ui.Rect(r.X, r.Y+cellW-20, r.W, 14), it.Name, 9.5, 400, p.muted, ui.SurfaceAlignCenter)
		if a.clickT > 0.05 {
			if mx, my, ok := a.mouse(); ok && insideRect(r, mx, my) {
				iSel = i
				a.toast, a.toastT = "已选图标："+it.Name, 1.2
			}
		}
		x += cellW + 8
		_ = colsN
	}

	// ---- 规范说明 ----
	cols := g.cols(2, 120)
	in = cx.Card(cols[0], "渲染方式", "字形字体 + MeasureText 量宽，任意字号都不模糊")
	cx.TextIn(ui.Rect(in.X, in.Y, in.W, 18), "图标即字符：同一段文字绘制管线，无需纹理图集。", 11.5, 400, p.inkSub, ui.SurfaceAlignLeft)
	cx.Kbd(ui.Rect(in.X, in.Y+28, in.W, 22), []string{"Surface", "Text", "MeasureText"})

	in = cx.Card(cols[1], "运行时注册", "图标表是普通切片，追加一项即注册一个图标")
	for i, kv := range [][2]string{{"总数", fmtInt(len(iconSet))}, {"当前尺寸", fmtInt(int(iSize)) + " px"}, {"当前颜色", colors[iColor%len(colors)]}} {
		yy := in.Y + float32(i)*26
		cx.TextIn(ui.Rect(in.X, yy, 100, 18), kv[0], 11, 400, p.muted, ui.SurfaceAlignLeft)
		cx.TextIn(ui.Rect(in.X+100, yy, in.W-100, 18), kv[1], 11, 500, p.inkSub, ui.SurfaceAlignRight)
	}

	g.end()
}

// contains 子串包含（忽略大小写）。
func contains(s, sub string) bool {
	if sub == "" {
		return true
	}
	ls, lbs := lower(s), lower(sub)
	for i := 0; i+len(lbs) <= len(ls); i++ {
		if ls[i:i+len(lbs)] == lbs {
			return true
		}
	}
	return false
}

// lower 小写化（仅处理 ASCII）。
func lower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}
