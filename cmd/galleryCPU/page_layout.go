// guis — galleryCPU：布局与仪表盘页（对标 cmd/gallery 的 layout）
// 统计卡 / 网格 / 换行 / 瀑布流 / 叠层 / 响应式 + 活动列表。

package main

import (
	"math"

	"github.com/2252688138/Guis/ui"
)

// pageLayout 第 5 页：布局与仪表盘。
func (a *app) pageLayout(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("布局与仪表盘", "Flex / 网格 / 换行 / 瀑布流 / 叠层 / 响应式 / 统计卡")

	// ---- 统计卡 ----
	cols := g.cols(4, 92)
	stats := [][3]string{
		{"今日活跃", "8,214", "+12.4%"},
		{"平均耗时", "42 ms", "-3.2%"},
		{"CPU 占用", "18%", "+1.6%"},
		{"内存", "286 MB", "-0.8%"},
	}
	for i, s := range stats {
		cx.Stat(cols[i], s[0], s[1], s[2], i != 2)
	}

	// ---- 网格 / 换行 ----
	cols = g.cols(2, 210)
	in := cx.Card(cols[0], "网格布局", "固定列数，列间等距；窗口变窄时自动减少列数")
	gw := (in.W - 16) / 3
	for i := 0; i < 6; i++ {
		r := ui.Rect(in.X+float32(i%3)*(gw+8), in.Y+float32(i/3)*(gw+8), gw, 62)
		cx.S.FillRoundRect(r, 9, fx(p.accent, 0.12+0.05*float32(i%3)))
		cx.S.StrokeRoundRect(r, 9, 1, fx(p.accent, 0.3))
		cx.TextMid(r, fmtInt(i+1), 15, 600, p.accent)
	}

	in = cx.Card(cols[1], "换行布局", "宽度不够自动换行，每项宽度固定")
	bx := in.X
	by := in.Y
	for i := 0; i < 7; i++ {
		label := []string{"紧凑", "标准", "宽松", "瀑布", "叠层", "响应式", "自适应"}[i]
		w, _ := cx.Measure(label, 11, 400)
		bw := w + 22
		if bx+bw > in.X+in.W {
			bx = in.X
			by += 34
		}
		r := ui.Rect(bx, by, bw, 26)
		cx.S.FillRoundRect(r, 13, p.card)
		cx.S.StrokeRoundRect(r, 13, 1, p.border)
		cx.TextMid(r, label, 11, 400, p.inkSub)
		bx += bw + 8
	}

	// ---- 瀑布流 ----
	row := g.row(200)
	in = cx.Card(row, "瀑布流", "三列不等高，按最短列依次放入（CPU 逐块摆放）")
	heights := [][]float32{{104, 62}, {78, 88}, {64, 102}}
	cw := (in.W - 20) / 3
	for ci := 0; ci < 3; ci++ {
		y := in.Y
		for _, h := range heights[ci] {
			r := ui.Rect(in.X+float32(ci)*(cw+10), y, cw, h)
			cx.S.FillRoundRect(r, 9, fx(p.accent2, 0.16))
			cx.S.StrokeRoundRect(r, 9, 1, fx(p.accent2, 0.32))
			cx.TextIn(ui.Rect(r.X+10, r.Y+8, r.W-20, 16), "瀑布流块", 11, 600, p.inkSub, ui.SurfaceAlignLeft)
			cx.TextIn(ui.Rect(r.X+10, r.Y+26, r.W-20, 14), fmtInt(int(h))+" px", 10, 400, p.muted, ui.SurfaceAlignLeft)
			y += h + 8
		}
	}

	// ---- 叠层 + 活动列表 ----
	cols = g.cols(2, 190)
	in = cx.Card(cols[0], "叠层 / Z 序", "后画的盖住先画的，命中区也按同样顺序倒查")
	for i := 0; i < 3; i++ {
		off := float32(i) * 20
		r := ui.Rect(in.X+off, in.Y+off, in.W*0.62, 54)
		cx.S.Shadow(r, 9, 14, 0, 5, "rgba(0,0,0,0.24)")
		cx.S.FillRoundRect(r, 9, mix(p.card, p.accent, 0.10+0.12*float32(i)))
		cx.S.StrokeRoundRect(r, 9, 1, fx(p.accent, 0.35))
		cx.TextIn(ui.Rect(r.X+12, r.Y+8, r.W-24, 16), "层级 "+fmtInt(i+1), 11, 600, p.ink, ui.SurfaceAlignLeft)
		cx.TextIn(ui.Rect(r.X+12, r.Y+26, r.W-24, 14), "z-index 越大越靠上", 10, 400, p.muted, ui.SurfaceAlignLeft)
	}

	in = cx.Card(cols[1], "活动列表", "时间轴 + 状态点")
	acts := []struct{ t, s, c string }{
		{"12:04", "构建完成，耗时 3.2s", p.ok},
		{"11:48", "新增 4 个 CPU 组件", p.accent},
		{"10:22", "修复图表渐变溢出", p.warn},
		{"09:01", "首次提交组件库", p.muted},
	}
	for i, it := range acts {
		y := in.Y + float32(i)*34
		cx.S.FillCircle(in.X+6, y+9, 4, it.c)
		if i < len(acts)-1 {
			cx.S.FillRect(ui.Rect(in.X+5, y+14, 1.6, 20), fx(p.border, 0.9))
		}
		cx.TextIn(ui.Rect(in.X+20, y, 44, 18), it.t, 11, 600, p.inkSub, ui.SurfaceAlignLeft)
		cx.TextIn(ui.Rect(in.X+68, y, in.W-72, 18), it.s, 11, 400, p.inkSub, ui.SurfaceAlignLeft)
	}

	// ---- 响应式提示 ----
	row = g.row(64)
	in = cx.Card(row, "响应式", "布局跟随可用宽度：拖窗口看列数与卡片宽度实时变化")
	w := c.W
	colsN := 1
	switch {
	case w >= 1100:
		colsN = 4
	case w >= 860:
		colsN = 3
	case w >= 620:
		colsN = 2
	}
	cx.TextIn(ui.Rect(in.X, in.Y+2, in.W, 18), "当前视口 "+fmtInt(int(w))+" px → "+fmtInt(colsN)+" 列", 11.5, 400, p.inkSub, ui.SurfaceAlignLeft)
	for i := 0; i < colsN; i++ {
		bw := (in.W - float32(colsN-1)*8) / float32(colsN)
		cx.S.FillRoundRect(ui.Rect(in.X+float32(i)*(bw+8), in.Y+26, bw, 8), 4, fx(p.accent, 0.55))
	}

	if a.playAnim {
		a.dirty = true
	}
	g.end()
}

// animWave 呼吸 / 漂浮用的正弦值（0~1）。
func animSin(t, speed float32) float32 {
	return float32(0.5 + 0.5*math.Sin(float64(t*speed)))
}
