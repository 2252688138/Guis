// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 常用可视化控件：进度环 / 迷你折线 / 柱状 / 雷达 / 滚动波形 / 粒子。
// 全部是纯 CPU 绘制，画在任意 Surface 上（也可以画在离屏图层里缓存）。
//
//	st.OnFrame(func(s *ui.Surface, dt float32) {
//	    s.Clear("#0b1220")
//	    wave.Push(nextSample())
//	    wave.Draw(s, ui.Rect(8, 8, 304, 120))
//	    gauge.Draw(s, ui.SurfacePoint{X: 160, Y: 220}, 48)
//	})

import (
	"fmt"
	"math"
	"math/rand"
)

func surfaceClamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// surfaceNorm 把值映射到 0~1（Max<=Min 时返回 0）。
func surfaceNorm(v, lo, hi float64) float32 {
	if hi <= lo {
		return 0
	}
	return surfaceClamp(float32((v-lo)/(hi-lo)), 0, 1)
}

// SurfaceGauge 环形进度 / 仪表盘。
type SurfaceGauge struct {
	// Value / Max 当前值与满量程。
	Value, Max float64
	// Width 环宽（0 = 半径的 16%）。
	Width float32
	// Track / Color 轨道色与进度色（Color 空时用主题蓝）。
	Track, Color string
	// Grad 进度渐变（非空时覆盖 Color）。
	Grad *SurfaceGradient
	// Start / Span 起始角与总跨度（弧度，0 = 正右；默认 -90° / 360°）。
	Start, Span float32
	// Text 中心文字（空 = 显示百分比）。
	Text string
	// TextColor / SubText 中心文字颜色与下方小字。
	TextColor, SubText string
}

// Draw 在圆心 c、半径 r 处绘制。
func (g *SurfaceGauge) Draw(s *Surface, c SurfacePoint, r float32) {
	if s == nil || r <= 0 {
		return
	}
	mx := g.Max
	if mx <= 0 {
		mx = 1
	}
	v := surfaceNorm(g.Value, 0, mx)
	start, span := g.Start, g.Span
	if span == 0 {
		start, span = -math.Pi/2, 2*math.Pi
	}
	width := g.Width
	if width <= 0 {
		width = r * 0.16
	}
	track := g.Track
	if track == "" {
		track = "#ffffff1f"
	}
	color := g.Color
	if color == "" {
		color = "#4c8dff"
	}
	rr := r - width/2
	s.Arc(c.X, c.Y, rr, width, start, start+span, track)
	if v > 0 {
		if g.Grad != nil {
			defer s.Brush(g.Grad)()
			color = ""
		}
		s.Arc(c.X, c.Y, rr, width, start, start+span*v, color)
	}
	label := g.Text
	if label == "" {
		label = fmt.Sprintf("%.0f%%", v*100)
	}
	labelColor := g.TextColor
	if labelColor == "" {
		labelColor = "#e2e8f0"
	}
	st := SurfaceTextStyle{Color: labelColor, Align: SurfaceAlignCenter}
	lw, lh := s.MeasureText(label, st)
	ty := c.Y - lh/2
	if g.SubText != "" {
		ty -= lh * 0.35
	}
	if lw > 0 {
		s.Text(c.X-lw/2, ty, label, st)
	}
	if g.SubText != "" {
		sub := SurfaceTextStyle{Color: "#94a3b8", Align: SurfaceAlignCenter}
		if sw, _ := s.MeasureText(g.SubText, sub); sw > 0 {
			s.Text(c.X-sw/2, ty+lh+2, g.SubText, sub)
		}
	}
}

// SurfaceSparkline 迷你折线 / 面积图。
type SurfaceSparkline struct {
	// Values 数据序列（从左到右）。
	Values []float64
	// Min / Max 值域（都为 0 时自动取数据范围）。
	Min, Max float64
	// Line / Fill 线条色与面积填充色（Fill 空 = 不填充）。
	Line, Fill string
	// Width 线宽（默认 1.5）。
	Width float32
	// Grad 面积填充渐变（非空时覆盖 Fill）。
	Grad *SurfaceGradient
	// Baseline 是否画一条底部基线。
	Baseline      bool
	BaselineColor string
}

// Draw 绘制到矩形 r。
func (sp *SurfaceSparkline) Draw(s *Surface, r RectF) {
	if s == nil || r.Empty() || len(sp.Values) < 2 {
		return
	}
	lo, hi := sp.Min, sp.Max
	if lo == 0 && hi == 0 {
		lo, hi = sp.Values[0], sp.Values[0]
		for _, v := range sp.Values[1:] {
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	if hi <= lo {
		hi = lo + 1
	}
	if sp.Baseline {
		c := sp.BaselineColor
		if c == "" {
			c = "#ffffff1a"
		}
		s.Line(r.X, r.Y+r.H, r.X+r.W, r.Y+r.H, 1, c)
	}
	n := len(sp.Values)
	pts := make([]SurfacePoint, n)
	step := r.W / float32(n-1)
	for i, v := range sp.Values {
		pts[i] = SurfacePoint{X: r.X + float32(i)*step, Y: r.Y + r.H*(1-surfaceNorm(v, lo, hi))}
	}
	if sp.Fill != "" || sp.Grad != nil {
		poly := make([]SurfacePoint, 0, n+2)
		poly = append(poly, pts...)
		poly = append(poly, SurfacePoint{X: r.X + r.W, Y: r.Y + r.H}, SurfacePoint{X: r.X, Y: r.Y + r.H})
		if sp.Grad != nil {
			defer s.Brush(sp.Grad)()
			s.FillPolygon(poly, "")
		} else {
			s.FillPolygon(poly, sp.Fill)
		}
	}
	width := sp.Width
	if width <= 0 {
		width = 1.5
	}
	color := sp.Line
	if color == "" {
		color = "#38bdf8"
	}
	s.Polyline(pts, width, color)
}

// SurfaceBars 柱状图（可带底槽与标签）。
type SurfaceBars struct {
	Values   []float64
	Min, Max float64
	// Color 柱子颜色；Track 底槽颜色（空 = 不画底槽）。
	Color, Track string
	// Radius 柱顶圆角。
	Radius float32
	// Gap 柱间距（默认柱宽的 25%）。
	Gap float32
	// Grad 柱子渐变（非空时覆盖 Color）。
	Grad *SurfaceGradient
	// Labels / LabelColor 底部标签。
	Labels     []string
	LabelColor string
}

// Draw 绘制到矩形 r。
func (b *SurfaceBars) Draw(s *Surface, r RectF) {
	if s == nil || r.Empty() || len(b.Values) == 0 {
		return
	}
	lo, hi := b.Min, b.Max
	if lo == 0 && hi == 0 {
		hi = 0
		for _, v := range b.Values {
			if v > hi {
				hi = v
			}
		}
		if hi <= 0 {
			hi = 1
		}
	}
	if hi <= lo {
		hi = lo + 1
	}
	n := len(b.Values)
	gap := b.Gap
	if gap <= 0 {
		gap = r.W / float32(n) * 0.25
	}
	bw := (r.W - gap*float32(n-1)) / float32(n)
	if bw <= 0 {
		return
	}
	labelH := float32(0)
	if len(b.Labels) > 0 {
		labelH = 16
	}
	plotH := r.H - labelH
	rad := b.Radius
	if rad <= 0 {
		rad = minf(bw*0.35, 6)
	}
	for i, v := range b.Values {
		x := r.X + float32(i)*(bw+gap)
		if b.Track != "" {
			s.FillRoundRect(Rect(x, r.Y, bw, plotH), rad, b.Track)
		}
		h := plotH * surfaceNorm(v, lo, hi)
		if h > 0 {
			fill := b.Color
			if fill == "" {
				fill = "#4c8dff"
			}
			draw := func() {
				if b.Grad != nil {
					defer s.Brush(b.Grad)()
					s.FillRoundRect(Rect(x, r.Y+plotH-h, bw, h), rad, "")
				} else {
					s.FillRoundRect(Rect(x, r.Y+plotH-h, bw, h), rad, fill)
				}
			}
			draw()
		}
		if len(b.Labels) > i && b.Labels[i] != "" {
			c := b.LabelColor
			if c == "" {
				c = "#94a3b8"
			}
			st := SurfaceTextStyle{Color: c, Ellipsis: true, MaxW: bw}
			lw, _ := s.MeasureText(b.Labels[i], st)
			lx := x + (bw-lw)/2
			s.Text(lx, r.Y+plotH+2, b.Labels[i], st)
		}
	}
}

// SurfaceRadar 雷达图。
type SurfaceRadar struct {
	// Axes 轴标签（长度决定轴数）。
	Axes []string
	// Series 每组的数值序列（长度 = 轴数）。
	Series [][]float64
	// Max 满量程（0 = 自动）。
	Max float64
	// Colors 每组颜色。
	Colors []string
	// Grid 网格颜色。
	Grid string
}

// Draw 在圆心 c、半径 r 处绘制（顺时针，第一根轴指向正上方）。
func (rd *SurfaceRadar) Draw(s *Surface, c SurfacePoint, r float32) {
	if s == nil || r <= 0 || len(rd.Axes) < 3 {
		return
	}
	n := len(rd.Axes)
	mx := rd.Max
	if mx <= 0 {
		mx = 1
		for _, ser := range rd.Series {
			for _, v := range ser {
				if v > mx {
					mx = v
				}
			}
		}
	}
	grid := rd.Grid
	if grid == "" {
		grid = "#ffffff1f"
	}
	ang := func(i int) float32 { return -math.Pi/2 + 2*math.Pi*float32(i)/float32(n) }
	// 同心多边形网格
	for ring := 1; ring <= 4; ring++ {
		k := float32(ring) / 4
		pts := make([]SurfacePoint, n)
		for i := 0; i < n; i++ {
			a := ang(i)
			pts[i] = SurfacePoint{X: c.X + r*k*float32(math.Cos(float64(a))), Y: c.Y + r*k*float32(math.Sin(float64(a)))}
		}
		s.Polyline(append(pts, pts[0]), 1, grid)
	}
	// 轴线
	for i := 0; i < n; i++ {
		a := ang(i)
		s.Line(c.X, c.Y, c.X+r*float32(math.Cos(float64(a))), c.Y+r*float32(math.Sin(float64(a))), 1, grid)
	}
	for si, ser := range rd.Series {
		if len(ser) < n {
			continue
		}
		color := "#4c8dff"
		if si < len(rd.Colors) && rd.Colors[si] != "" {
			color = rd.Colors[si]
		}
		pts := make([]SurfacePoint, n)
		for i := 0; i < n; i++ {
			k := surfaceNorm(ser[i], 0, mx)
			a := ang(i)
			pts[i] = SurfacePoint{X: c.X + r*k*float32(math.Cos(float64(a))), Y: c.Y + r*k*float32(math.Sin(float64(a)))}
		}
		s.FillPolygon(pts, surfaceAlpha(color, 0.22))
		s.Polyline(append(pts, pts[0]), 1.5, color)
	}
	// 轴标签
	st := SurfaceTextStyle{Color: "#94a3b8"}
	for i := 0; i < n && i < len(rd.Axes); i++ {
		a := ang(i)
		w, h := s.MeasureText(rd.Axes[i], st)
		if w <= 0 {
			continue
		}
		lx := c.X + (r+8)*float32(math.Cos(float64(a))) - w/2
		ly := c.Y + (r+8)*float32(math.Sin(float64(a))) - h/2
		s.Text(lx, ly, rd.Axes[i], st)
	}
}

// SurfaceWave 滚动波形（示波器 / 音量条）。
type SurfaceWave struct {
	// Samples 采样序列，值域 -1~1。
	Samples []float32
	// Cap 最大保留采样数（默认 256）。
	Cap int
	// Line / Fill 线条色与面积填充色。
	Line, Fill string
	// Width 线宽（默认 1.5）。
	Width float32
	// Grad 面积渐变（非空时覆盖 Fill）。
	Grad *SurfaceGradient
}

// Push 追加一个采样（自动丢弃最旧的）。
func (w *SurfaceWave) Push(v float32) {
	if w.Cap <= 0 {
		w.Cap = 256
	}
	if v < -1 {
		v = -1
	} else if v > 1 {
		v = 1
	}
	w.Samples = append(w.Samples, v)
	if len(w.Samples) > w.Cap {
		w.Samples = append(w.Samples[:0], w.Samples[len(w.Samples)-w.Cap:]...)
	}
}

// Draw 绘制到矩形 r（中线为 0）。
func (w *SurfaceWave) Draw(s *Surface, r RectF) {
	if s == nil || r.Empty() || len(w.Samples) < 2 {
		return
	}
	n := len(w.Samples)
	cap := w.Cap
	if cap <= 0 {
		cap = n
	}
	step := r.W / float32(cap-1)
	if cap <= 1 {
		step = 0
	}
	mid := r.Y + r.H/2
	amp := r.H / 2
	pts := make([]SurfacePoint, n)
	off := float32(cap - n)
	for i, v := range w.Samples {
		pts[i] = SurfacePoint{X: r.X + (off+float32(i))*step, Y: mid - v*amp}
	}
	if w.Fill != "" || w.Grad != nil {
		poly := make([]SurfacePoint, 0, n+2)
		poly = append(poly, pts...)
		poly = append(poly, SurfacePoint{X: pts[n-1].X, Y: mid}, SurfacePoint{X: pts[0].X, Y: mid})
		if w.Grad != nil {
			defer s.Brush(w.Grad)()
			s.FillPolygon(poly, "")
		} else {
			s.FillPolygon(poly, w.Fill)
		}
	}
	width := w.Width
	if width <= 0 {
		width = 1.5
	}
	color := w.Line
	if color == "" {
		color = "#22d3ee"
	}
	s.Polyline(pts, width, color)
}

// surfaceParticle 粒子状态。
type surfaceParticle struct {
	x, y, vx, vy float32
	size         float32
	ci           int
}

// SurfaceParticles 轻量粒子系统（星空 / 彩屑 / 呼吸点阵）。
type SurfaceParticles struct {
	// Count 粒子数（默认 64）。
	Count int
	// Speed 基础速度（逻辑像素/秒，默认 30）。
	Speed float32
	// Size 粒子半径（默认 1.6）。
	Size float32
	// Gravity 竖直加速度（正数向下）。
	Gravity float32
	// Wrap 越界后从另一侧回绕（否则在边界反弹）。
	Wrap bool
	// Colors 颜色池。
	Colors []string
	// Fade 是否按位置淡出（顶部淡）。
	Fade bool

	parts []surfaceParticle
	rnd   *rand.Rand
}

func (p *SurfaceParticles) ensure() {
	if p.Count <= 0 {
		p.Count = 64
	}
	if p.Speed <= 0 {
		p.Speed = 30
	}
	if p.Size <= 0 {
		p.Size = 1.6
	}
	if p.rnd == nil {
		p.rnd = rand.New(rand.NewSource(1))
	}
	if len(p.Colors) == 0 {
		p.Colors = []string{"#4c8dff", "#22d3ee", "#a855f7"}
	}
	if len(p.parts) == p.Count {
		return
	}
	p.parts = make([]surfaceParticle, p.Count)
	for i := range p.parts {
		p.parts[i] = surfaceParticle{
			x:    p.rnd.Float32(),
			y:    p.rnd.Float32(),
			vx:   (p.rnd.Float32() - 0.5) * p.Speed,
			vy:   (p.rnd.Float32() - 0.5) * p.Speed,
			size: p.Size * (0.6 + p.rnd.Float32()*0.8),
			ci:   p.rnd.Intn(len(p.Colors)),
		}
	}
}

// Update 推进一帧（dt 为秒，w/h 为区域逻辑尺寸，粒子坐标按 0~1 归一化保存）。
func (p *SurfaceParticles) Update(dt float32, w, h float32) {
	p.ensure()
	if w <= 0 || h <= 0 || dt <= 0 {
		return
	}
	for i := range p.parts {
		pt := &p.parts[i]
		pt.vy += p.Gravity * dt
		pt.x += pt.vx * dt / w
		pt.y += pt.vy * dt / h
		if p.Wrap {
			if pt.x < 0 {
				pt.x += 1
			} else if pt.x > 1 {
				pt.x -= 1
			}
			if pt.y < 0 {
				pt.y += 1
			} else if pt.y > 1 {
				pt.y -= 1
			}
		} else {
			if pt.x < 0 {
				pt.x, pt.vx = 0, -pt.vx
			} else if pt.x > 1 {
				pt.x, pt.vx = 1, -pt.vx
			}
			if pt.y < 0 {
				pt.y, pt.vy = 0, -pt.vy
			} else if pt.y > 1 {
				pt.y, pt.vy = 1, -pt.vy
			}
		}
	}
}

// Draw 绘制到矩形 r。
func (p *SurfaceParticles) Draw(s *Surface, r RectF) {
	if s == nil || r.Empty() {
		return
	}
	p.ensure()
	for _, pt := range p.parts {
		x := r.X + pt.x*r.W
		y := r.Y + pt.y*r.H
		color := p.Colors[pt.ci]
		if p.Fade {
			color = surfaceAlpha(color, 0.25+0.75*pt.y)
		}
		s.FillCircle(x, y, pt.size, color)
	}
}

// surfaceAlpha 给颜色附加不透明度（支持 #RGB / #RRGGBB / #RRGGBBAA）。
func surfaceAlpha(color string, a float32) string {
	a = surfaceClamp(a, 0, 1)
	alpha := int(a*255 + 0.5)
	switch len(color) {
	case 4: // #RGB
		return fmt.Sprintf("#%c%c%c%c%c%c%02x",
			color[1], color[1], color[2], color[2], color[3], color[3], alpha)
	case 7: // #RRGGBB
		return fmt.Sprintf("%s%02x", color, alpha)
	case 9: // #RRGGBBAA → 覆盖 alpha
		return fmt.Sprintf("%s%02x", color[:7], alpha)
	}
	return color
}
