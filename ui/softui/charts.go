// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 数据可视化：折线 / 柱状 / 环形 / 迷你走势。
//
// 全部用 ui.Surface 的折线、多边形、圆弧原语自绘；ui 包里的
// SurfaceSparkline / SurfaceBars / SurfaceGauge / SurfaceRadar / SurfaceWave
// 也可以直接叠在同一块 Surface 上用（它们是同源的纯 CPU 组件）。

import "github.com/2252688138/Guis/ui"

// maxOf 一组序列里的最大值（空序列返回 0）。
func maxOf(series [][]float32) float32 {
	m := float32(0)
	for _, s := range series {
		for _, v := range s {
			if v > m {
				m = v
			}
		}
	}
	return m
}

// gridLines 横向网格线（含底轴）。
func (c *Ctx) gridLines(r ui.RectF, n int) {
	p := c.Pal
	for i := 0; i <= n; i++ {
		y := r.Y + r.H*float32(i)/float32(n)
		col := p.Fade(p.Ink, 0.05)
		if i == n {
			col = p.Fade(p.Ink, 0.14)
		}
		c.S.FillRect(ui.Rect(r.X, y, r.W, 1), col)
	}
}

// LineChart 折线图（可多序列），自动按最大值归一，末点画圆点。
func (c *Ctx) LineChart(r ui.RectF, series [][]float32, colors []string) {
	p := c.Pal
	if len(series) == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	c.gridLines(r, 3)
	max := maxOf(series)
	if max <= 0 {
		max = 1
	}
	for si, s := range series {
		if len(s) < 2 {
			continue
		}
		col := p.Accent
		if si < len(colors) && colors[si] != "" {
			col = colors[si]
		}
		pts := make([]ui.SurfacePoint, len(s))
		for i, v := range s {
			x := r.X + r.W*float32(i)/float32(len(s)-1)
			y := r.Y + r.H*(1-clamp01(v/max))
			pts[i] = ui.SurfacePoint{X: x, Y: y}
		}
		area := make([]ui.SurfacePoint, 0, len(pts)+2)
		area = append(area, ui.SurfacePoint{X: pts[0].X, Y: r.Y + r.H})
		area = append(area, pts...)
		area = append(area, ui.SurfacePoint{X: pts[len(pts)-1].X, Y: r.Y + r.H})
		c.S.FillPolygon(area, rgba(col, 0.10))
		c.S.Polyline(pts, 2, col)
		last := pts[len(pts)-1]
		c.S.FillCircle(last.X, last.Y, 3.5, col)
	}
}

// BarChart 柱状图（labels 可空，按需画底部标签）。
func (c *Ctx) BarChart(r ui.RectF, vals []float32, labels []string, color string) {
	p := c.Pal
	if len(vals) == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	if color == "" {
		color = p.Accent
	}
	labelH := float32(0)
	if len(labels) > 0 {
		labelH = 16
	}
	plot := ui.Rect(r.X, r.Y, r.W, r.H-labelH)
	c.gridLines(plot, 3)
	max := float32(0)
	for _, v := range vals {
		if v > max {
			max = v
		}
	}
	if max <= 0 {
		max = 1
	}
	n := len(vals)
	gap := float32(8)
	if n > 1 && r.W/float32(n) < 24 {
		gap = 3
	}
	bw := (plot.W - gap*float32(n-1)) / float32(n)
	if bw < 2 {
		bw = 2
	}
	for i, v := range vals {
		x := plot.X + (bw+gap)*float32(i)
		h := plot.H * clamp01(v/max)
		if h < 1 {
			h = 1
		}
		bar := ui.Rect(x, plot.Y+plot.H-h, bw, h)
		c.S.FillRoundRect(bar, minf(4, bw/2), color)
		c.S.FillRoundRect(ui.Rect(x, plot.Y+plot.H-h, bw, minf(3, h)), minf(4, bw/2), mix(color, "#ffffff", 0.25))
		if i < len(labels) {
			c.TextIn(ui.Rect(x-bw/2, plot.Y+plot.H+1, bw*2, labelH-1), labels[i], fsSmall-1, wtRegular, p.Muted, ui.SurfaceAlignCenter)
		}
	}
}

// Donut 环形图（parts 为各段数值，自动归一；colors 不足时用强调色）。
func (c *Ctx) Donut(cx, cy, rad, width float32, parts []float32, colors []string) {
	p := c.Pal
	total := float32(0)
	for _, v := range parts {
		total += v
	}
	if total <= 0 {
		return
	}
	c.S.StrokeCircle(cx, cy, rad, width, p.Fade(p.Ink, 0.06))
	ang := float32(-90)
	for i, v := range parts {
		span := 360 * v / total
		col := p.Accent
		if i < len(colors) && colors[i] != "" {
			col = colors[i]
		}
		if span > 1.5 {
			c.S.Arc(cx, cy, rad, width, ang+0.8, ang+span-0.8, col)
		}
		ang += span
	}
}

// Sparkline 迷你走势（无网格、无端点，适合塞进表格单元格或统计卡）。
func (c *Ctx) Sparkline(r ui.RectF, vals []float32, color string) {
	p := c.Pal
	if len(vals) < 2 || r.W <= 0 || r.H <= 0 {
		return
	}
	if color == "" {
		color = p.Accent
	}
	max := maxOf([][]float32{vals})
	if max <= 0 {
		max = 1
	}
	pts := make([]ui.SurfacePoint, len(vals))
	for i, v := range vals {
		pts[i] = ui.SurfacePoint{
			X: r.X + r.W*float32(i)/float32(len(vals)-1),
			Y: r.Y + r.H*(1-clamp01(v/max)),
		}
	}
	area := make([]ui.SurfacePoint, 0, len(pts)+2)
	area = append(area, ui.SurfacePoint{X: pts[0].X, Y: r.Y + r.H})
	area = append(area, pts...)
	area = append(area, ui.SurfacePoint{X: pts[len(pts)-1].X, Y: r.Y + r.H})
	c.S.FillPolygon(area, rgba(color, 0.12))
	c.S.Polyline(pts, 1.5, color)
}
