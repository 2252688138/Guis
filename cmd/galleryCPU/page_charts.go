// guis — galleryCPU：图表页（对标 cmd/gallery 的 charts）
// 折线 + 面积 / 柱状 / 饼 / 环形 / 雷达 / 散点 / 仪表 / 迷你图，全部 CPU 光栅。

package main

import (
	"math"

	"github.com/2252688138/Guis/ui"
)

// pageCharts 第 6 页：图表组件。
func (a *app) pageCharts(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("图表组件", "18 种图形 · 纯 CPU 光栅 · 跟随主题，数据不变时静止不重绘")

	ph := a.t * 0.6
	line1 := a.series(64, ph, 0.45, 0.28)
	line2 := a.series(64, ph+1.2, 0.35, 0.22)

	// ---- 折线 + 面积 ----
	row := g.row(220)
	cx.Card(row, "折线图 / 面积图", "两条序列 + 渐变填充 + 网格线")
	plot := ui.Rect(row.X+16, row.Y+58, row.W-32, row.H-80)
	a.lineChart(p, plot, [][]float32{line1, line2}, []string{p.accent, p.accent2})

	// ---- 柱状 + 环形 ----
	cols := g.cols(2, 210)
	cx.Card(cols[0], "柱状图", "带数值标签与基线")
	a.barChart(p, ui.Rect(cols[0].X+16, cols[0].Y+58, cols[0].W-32, cols[0].H-78),
		[]float32{38, 62, 47, 81, 55, 70, 44}, []string{"一", "二", "三", "四", "五", "六", "日"}, p.accent)

	cx.Card(cols[1], "环形图 / 饼图", "中空圆环 + 中心汇总")
	a.donut(p, cols[1].X+cols[1].W*0.32, cols[1].Y+cols[1].H*0.6, minF(cols[1].H*0.28, 58), 16,
		[]float32{38, 26, 20, 16}, []string{p.accent, p.accent2, p.ok, p.warn}, "100%", "构成比")
	// 图例
	ly := cols[1].Y + 66
	for i, s := range []string{"研发", "设计", "运营", "其他"} {
		y := ly + float32(i)*22
		cx.S.FillRoundRect(ui.Rect(cols[1].X+cols[1].W*0.62, y+4, 8, 8), 4, []string{p.accent, p.accent2, p.ok, p.warn}[i])
		cx.TextIn(ui.Rect(cols[1].X+cols[1].W*0.62+14, y, 100, 16), s, 11, 400, p.inkSub, ui.SurfaceAlignLeft)
	}

	// ---- 雷达 / 散点 ----
	cols = g.cols(2, 200)
	cx.Card(cols[0], "雷达图", "六维能力值，多边形逐边描线")
	a.radarChart(p, cols[0].X+cols[0].W/2, cols[0].Y+cols[0].H*0.62, minF(cols[0].H*0.3, 62),
		[]string{"性能", "体积", "易用", "生态", "文档", "稳定"}, []float32{0.82, 0.66, 0.9, 0.7, 0.58, 0.86})

	cx.Card(cols[1], "散点图", "随机分布 + 趋势线")
	sc := ui.Rect(cols[1].X+16, cols[1].Y+58, cols[1].W-32, cols[1].H-78)
	a.scatterChart(p, sc, 60)

	// ---- 仪表 + 迷你图 ----
	cols = g.cols(3, 150)
	cx.Card(cols[0], "仪表盘", "半圆刻度 + 指针")
	a.gauge(p, cols[0].X+cols[0].W/2, cols[0].Y+cols[0].H*0.72, minF(cols[0].W*0.3, 46), 0.68, "负载", "68%", p.accent)

	cx.Card(cols[1], "迷你趋势", "柱 + 线混合，不占图表管线")
	mini := ui.Rect(cols[1].X+16, cols[1].Y+62, cols[1].W-32, 52)
	a.spark(p, mini, a.series(24, a.t*0.8, 0.5, 0.3), p.ok)
	cx.TextIn(ui.Rect(cols[1].X+16, cols[1].Y+120, cols[1].W-32, 16), "近 24 小时 QPS", 10.5, 400, p.muted, ui.SurfaceAlignLeft)

	cx.Card(cols[2], "实时波形", "每帧推进一格，滚动显示")
	a.waveChart(p, ui.Rect(cols[2].X+16, cols[2].Y+66, cols[2].W-32, 48), a.series(48, a.t*2, 0.5, 0.4), p.accent2)
	cx.TextIn(ui.Rect(cols[2].X+16, cols[2].Y+120, cols[2].W-32, 16), "音频电平模拟", 10.5, 400, p.muted, ui.SurfaceAlignLeft)

	if a.playAnim {
		a.dirty = true
	}
	g.end()
}

// radarChart 雷达图（六维）：底网格 + 数据多边形。
func (a *app) radarChart(p pal, cx, cy, rad float32, labels []string, vals []float32) {
	s := a.surf
	n := len(vals)
	pt := func(i int, v float32) (float32, float32) {
		ang := -math.Pi/2 + 2*math.Pi*float32(i)/float32(n)
		return cx + rad*v*float32(math.Cos(float64(ang))), cy + rad*v*float32(math.Sin(float64(ang)))
	}
	for ring := 1; ring <= 3; ring++ {
		v := float32(ring) / 3
		pts := make([]ui.SurfacePoint, n)
		for i := 0; i < n; i++ {
			x, y := pt(i, v)
			pts[i] = ui.SurfacePoint{X: x, Y: y}
		}
		s.Polyline(append(pts, pts[0]), 1, fx(p.border, 0.85))
	}
	for i := 0; i < n; i++ {
		x, y := pt(i, 1)
		s.Line(cx, cy, x, y, 1, fx(p.border, 0.6))
		lx, ly := pt(i, 1.22)
		a.textMid(ui.Rect(lx-22, ly-8, 44, 16), labels[i], 10, 400, p.muted)
	}
	pts := make([]ui.SurfacePoint, n)
	for i := 0; i < n; i++ {
		x, y := pt(i, vals[i%len(vals)])
		pts[i] = ui.SurfacePoint{X: x, Y: y}
	}
	s.FillPolygon(pts, fx(p.accent, 0.22))
	s.Polyline(append(pts, pts[0]), 1.8, p.accent)
	for _, q := range pts {
		s.FillCircle(q.X, q.Y, 2.4, p.accent)
	}
}

// scatterChart 散点图：伪随机分布 + 趋势线。
func (a *app) scatterChart(p pal, r ui.RectF, n int) {
	s := a.surf
	s.FillRoundRect(r, 8, fx(p.card, 0.6))
	for i := 0; i < n; i++ {
		fx1 := float32(i) / float32(n)
		jitter := float32(math.Sin(float64(float32(i)*12.9898)))*0.5 + 0.5
		x := r.X + 10 + fx1*(r.W-20)
		y := r.Y + r.H - 10 - (0.18+0.7*jitter)*(r.H-20)
		s.FillCircle(x, y, 2.6, fx(p.accent2, 0.75))
	}
	s.Line(r.X+10, r.Y+r.H-30, r.X+r.W-10, r.Y+22, 1.5, fx(p.warn, 0.8))
}
