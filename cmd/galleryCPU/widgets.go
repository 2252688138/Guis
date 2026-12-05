// guis — galleryCPU：纯 CPU 自绘控件与图表原语
// 本文件属于 main 包，与 main.go / pages.go 一起构成 galleryCPU 示例。

package main

import (
	"fmt"
	"math"

	"github.com/2252688138/Guis/ui"
)

// ---------------- 几何 / 命中 ----------------

// hit 一条命中区（立即模式：绘制时登记，点击时倒查）。
type hit struct {
	r  ui.RectF
	id string
}

func insideRect(r ui.RectF, x, y float32) bool {
	return x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

// area 登记命中区，并返回「鼠标是否在上面」（拖动中的控件恒为 true）。
func (a *app) area(id string, r ui.RectF) bool {
	if !a.noHit {
		a.hits = append(a.hits, hit{r: r, id: id})
	}
	if a.dragID == id {
		return true
	}
	mx, my, ok := a.mouse()
	return ok && insideRect(r, mx, my)
}

// press 该控件是否处于「刚被按下」的反馈窗口。
func (a *app) press(id string) bool {
	return a.clicked == id && a.clickT > 0
}

func insetF(r ui.RectF, dx, dy float32) ui.RectF {
	return ui.Rect(r.X+dx, r.Y+dy, r.W-dx*2, r.H-dy*2)
}

// hsplit 把矩形水平 n 等分后取第 i 份。
func hsplit(r ui.RectF, i, n int, gap float32) ui.RectF {
	w := (r.W - gap*float32(n-1)) / float32(n)
	return ui.Rect(r.X+float32(i)*(w+gap), r.Y, w, r.H)
}

// vsplit 把矩形垂直 n 等分后取第 i 份。
func vsplit(r ui.RectF, i, n int, gap float32) ui.RectF {
	h := (r.H - gap*float32(n-1)) / float32(n)
	return ui.Rect(r.X, r.Y+float32(i)*(h+gap), r.W, h)
}

// ---------------- 控件 ----------------

// 按钮样式。
const (
	btnPrimary = iota
	btnGhost
	btnDanger
)

// button 圆角按钮：渐变底 + 悬停提亮 + 按下 1px 下移。
func (a *app) button(p pal, r ui.RectF, id, label string, kind int) {
	s := a.surf
	hot := a.area(id, r)
	press := a.press(id)
	rr := r
	if press {
		rr = ui.Rect(r.X, r.Y+1.5, r.W, r.H-1.5)
	}
	var base, text string
	switch kind {
	case btnGhost:
		base, text = p.card, p.ink
	case btnDanger:
		base, text = p.danger, "#ffffff"
	default:
		base, text = p.accent, "#ffffff"
	}
	if kind == btnGhost {
		fill := base
		if hot {
			fill = mix(fill, p.accent, 0.16)
		}
		s.FillRoundRect(rr, 10, fill)
		s.StrokeRoundRect(rr, 10, 1, mix(p.border, p.accent, boolF(hot, 0.5, 0)))
	} else {
		c := base
		if hot {
			c = mix(base, "#ffffff", 0.16)
		}
		s.FillRoundRect(ui.Rect(rr.X+2, rr.Y+rr.H-3, rr.W-4, 4), 2, fx(base, 0.22))
		s.FillRoundRectGrad(rr, 10, ui.LinearGradient(rr.X, rr.Y, rr.X, rr.Y+rr.H,
			ui.Stop(0, mix(c, "#ffffff", 0.16)), ui.Stop(1, c)))
	}
	a.textMid(rr, label, 13, 700, text)
}

// toggleSwitch 只画开关（轨道 + 滑块），命中由调用方按整行登记。
func (a *app) toggleSwitch(p pal, r ui.RectF, on bool) {
	s := a.surf
	track := ui.Rect(r.X+r.W-46, r.Y+(r.H-24)/2, 46, 24)
	c := p.border
	if on {
		c = p.accent
	}
	s.FillRoundRect(track, 12, c)
	kx := track.X + 12
	if on {
		kx = track.X + track.W - 12
	}
	s.FillCircle(kx, track.Y+12, 9, "#ffffff")
	if on {
		s.FillCircle(kx, track.Y+12, 9, mix(p.accent, "#ffffff", 0.9))
	}
}

// switchRow 一行开关：标题 + 副标题 + 右侧开关。
func (a *app) switchRow(p pal, r ui.RectF, id, title, sub string, on bool) {
	hot := a.area(id, r)
	if hot {
		a.surf.FillRoundRect(r, 9, mix(p.panel, p.accent, 0.08))
	}
	a.txt(r.X+10, r.Y+8, title, 12.5, 700, p.ink)
	a.txt(r.X+10, r.Y+26, sub, 11, 400, p.muted)
	a.toggleSwitch(p, r, on)
}

// checkbox 勾选框 + 标签。
func (a *app) checkbox(p pal, x, y float32, id, label string, on bool) {
	s := a.surf
	w, _ := a.measure(label, 12.5, 400)
	r := ui.Rect(x, y, 22+w+10, 22)
	hot := a.area(id, r)
	box := ui.Rect(x, y+1, 20, 20)
	if on {
		s.FillRoundRect(box, 6, p.accent)
		s.Polyline([]ui.SurfacePoint{
			{X: box.X + 5, Y: box.Y + 10.5},
			{X: box.X + 8.5, Y: box.Y + 14},
			{X: box.X + 15, Y: box.Y + 6.5},
		}, 2, "#ffffff")
	} else {
		s.FillRoundRect(box, 6, mix(p.card, p.accent, boolF(hot, 0.14, 0)))
		s.StrokeRoundRect(box, 6, 1.4, mix(p.border, p.accent, boolF(hot, 0.6, 0)))
	}
	c := p.ink
	if hot {
		c = mix(p.ink, p.accent, 0.5)
	}
	a.txt(x+28, y+3, label, 12.5, 400, c)
}

// radio 单选框 + 标签。
func (a *app) radio(p pal, x, y float32, id, label string, on bool) {
	s := a.surf
	w, _ := a.measure(label, 12.5, 400)
	r := ui.Rect(x, y, 22+w+10, 22)
	hot := a.area(id, r)
	cx, cy := x+10, y+11
	if on {
		s.StrokeCircle(cx, cy, 8.5, 4.5, p.accent)
	} else {
		s.StrokeCircle(cx, cy, 8.5, 1.4, mix(p.border, p.accent, boolF(hot, 0.6, 0)))
	}
	a.txt(cx+18, y+3, label, 12.5, 400, p.ink)
}

// slider 滑块（支持拖动）：v 为 0~1。
func (a *app) slider(p pal, r ui.RectF, id string, v *float32, color string) {
	s := a.surf
	track := ui.Rect(r.X+12, r.Y+r.H/2-3, r.W-24, 6)
	hot := a.area(id, r)
	if a.dragID == id {
		x := clampF(a.dragX, track.X, track.X+track.W)
		*v = clampF((x-track.X)/track.W, 0, 1)
		hot = true
	}
	s.FillRoundRect(track, 3, mix(p.border, p.card, 0.45))
	if *v > 0.001 {
		fill := ui.Rect(track.X, track.Y, track.W*(*v), track.H)
		s.FillRoundRectGrad(fill, 3, ui.LinearGradient(fill.X, fill.Y, fill.X+fill.W, fill.Y,
			ui.Stop(0, mix(color, "#ffffff", 0.25)), ui.Stop(1, color)))
	}
	k := track.X + track.W*(*v)
	if hot {
		s.FillCircle(k, track.Y+3, 12, fx(color, 0.20))
	}
	s.FillCircle(k, track.Y+3, 8.5, "#ffffff")
	s.FillCircle(k, track.Y+3, 6, color)
	a.txtRight(ui.Rect(r.X+r.W-58, r.Y+r.H/2-8, 46, 16), fmt.Sprintf("%.0f%%", (*v)*100), 11.5, 700, p.inkSub)
}

// segmented 分段控件（页签式单选）。
func (a *app) segmented(p pal, r ui.RectF, id string, items []string, cur *int) {
	s := a.surf
	s.FillRoundRect(r, 10, mix(p.card, p.panel, 0.4))
	n := len(items)
	w := r.W / float32(n)
	for i, it := range items {
		ir := ui.Rect(r.X+float32(i)*w, r.Y, w, r.H)
		hot := a.area(fmt.Sprintf("%s:%d", id, i), ir)
		sel := *cur == i
		cell := insetF(ir, 3, 3)
		switch {
		case sel:
			s.FillRoundRect(ui.Rect(cell.X+2, cell.Y+cell.H-2, cell.W-4, 3), 1.5, fx("#000000", 0.12))
			s.FillRoundRect(cell, 8, p.accent)
		case hot:
			s.FillRoundRect(cell, 8, mix(p.card, p.accent, 0.14))
		}
		c := p.inkSub
		if sel {
			c = "#ffffff"
		}
		a.textMid(ir, it, 12, 700, c)
	}
}

// progressBar 进度条：stripe=true 时叠加流动斜纹（不确定进度）。
func (a *app) progressBar(p pal, r ui.RectF, v float32, color string, stripe bool) {
	s := a.surf
	s.FillRoundRect(r, r.H/2, mix(p.border, p.card, 0.5))
	v = clampF(v, 0, 1)
	if v <= 0.001 {
		return
	}
	fill := ui.Rect(r.X, r.Y, r.W*v, r.H)
	s.ClipRound(fill, r.H/2, func() {
		s.FillRoundRectGrad(fill, r.H/2, ui.LinearGradient(fill.X, fill.Y, fill.X+fill.W, fill.Y,
			ui.Stop(0, mix(color, "#ffffff", 0.28)), ui.Stop(1, color)))
		if stripe {
			off := float32(math.Mod(float64(a.t*38), 22))
			for x := fill.X - 22 + off; x < fill.X+fill.W; x += 11 {
				s.FillPolygon([]ui.SurfacePoint{
					{X: x, Y: fill.Y + fill.H},
					{X: x + 7, Y: fill.Y},
					{X: x + 12, Y: fill.Y},
					{X: x + 5, Y: fill.Y + fill.H},
				}, fx("#ffffff", 0.16))
			}
		}
	})
}

// badge 小徽章（返回占宽，便于并排摆放）。
func (a *app) badge(p pal, x, y float32, text, color string) float32 {
	w, _ := a.measure(text, 11, 700)
	r := ui.Rect(x, y, w+18, 20)
	a.surf.FillRoundRect(r, 10, mix(p.card, color, 0.22))
	a.surf.StrokeRoundRect(r, 10, 1, fx(color, 0.55))
	a.textMid(r, text, 11, 700, color)
	return r.W + 8
}

// card 卡片容器：圆角底 + 1px 边框 + 标题 / 副标题，返回内容区。
func (a *app) card(p pal, r ui.RectF, title, sub string) ui.RectF {
	s := a.surf
	// 硬阴影很贵：只画一条底部“落影”，面积从整卡降到几像素高
	s.FillRoundRect(ui.Rect(r.X+3, r.Y+r.H-5, r.W-6, 6), 3, fx("#000000", 0.10))
	s.FillRoundRect(r, 14, p.panel)
	s.StrokeRoundRect(r, 14, 1, p.border)
	y := r.Y + 14
	if title != "" {
		a.txt(r.X+16, y, title, 13.5, 700, p.ink)
		y += 22
	}
	if sub != "" {
		a.txt(r.X+16, y, sub, 11, 400, p.muted)
		y += 16
	}
	return ui.Rect(r.X+16, y+8, r.W-32, r.Y+r.H-14-(y+8))
}

// avatar 圆形头像（内部一个首字母）。
func (a *app) avatar(p pal, cx, cy, rad float32, initial, color string) {
	s := a.surf
	s.FillCircleGrad(cx, cy, rad, ui.RadialGradient(cx-rad*0.3, cy-rad*0.3, rad*1.6,
		ui.Stop(0, mix(color, "#ffffff", 0.35)), ui.Stop(1, color)))
	a.textMid(ui.Rect(cx-rad, cy-rad, rad*2, rad*2), initial, rad*0.9, 700, "#ffffff")
}

func boolF(b bool, t, f float32) float32 {
	if b {
		return t
	}
	return f
}

// ---------------- 图表 ----------------

// lineChart 折线 + 面积（第一条曲线带渐变面积），末点画圆环。
func (a *app) lineChart(p pal, r ui.RectF, series [][]float32, colors []string) {
	s := a.surf
	for i := 0; i <= 4; i++ {
		y := r.Y + r.H*float32(i)/4
		s.FillRect(ui.Rect(r.X, y, r.W, 1), fx(p.border, 0.5))
	}
	for si, vals := range series {
		if len(vals) < 2 {
			continue
		}
		pts := make([]ui.SurfacePoint, len(vals))
		for i, v := range vals {
			x := r.X + r.W*float32(i)/float32(len(vals)-1)
			y := r.Y + r.H*(1-clampF(v, 0, 1))
			pts[i] = ui.SurfacePoint{X: x, Y: y}
		}
		color := colors[si%len(colors)]
		if si == 0 {
			poly := make([]ui.SurfacePoint, 0, len(pts)+2)
			poly = append(poly, pts...)
			poly = append(poly,
				ui.SurfacePoint{X: r.X + r.W, Y: r.Y + r.H},
				ui.SurfacePoint{X: r.X, Y: r.Y + r.H})
			// 面积用纯色半透明：渐变画笔要逐像素插值，在这里性价比不高
			s.FillPolygon(poly, fx(color, 0.16))
		}
		s.Polyline(pts, 2, color)
		last := pts[len(pts)-1]
		s.FillCircle(last.X, last.Y, 3.4, color)
		s.Ring(last.X, last.Y, 6.4, 1.4, fx(color, 0.45))
	}
}

// barChart 柱状图：鼠标下方的柱子高亮并显示数值。
func (a *app) barChart(p pal, r ui.RectF, vals []float32, labels []string, color string) {
	s := a.surf
	n := len(vals)
	if n == 0 {
		return
	}
	lw := float32(0)
	if len(labels) > 0 {
		lw = 20
	}
	body := ui.Rect(r.X, r.Y, r.W, r.H-lw)
	for i := 0; i <= 3; i++ {
		y := body.Y + body.H*float32(i)/3
		s.FillRect(ui.Rect(body.X, y, body.W, 1), fx(p.border, 0.5))
	}
	gap := body.W / float32(n) * 0.32
	bw := (body.W - gap*float32(n+1)) / float32(n)
	mx, my, hasMouse := a.mouse()
	hotIdx := -1
	if hasMouse && insideRect(body, mx, my) {
		hotIdx = clampI(int((mx-body.X-gap)/(bw+gap)), 0, n-1)
	}
	for i, v := range vals {
		x := body.X + gap + float32(i)*(bw+gap)
		h := body.H * clampF(v, 0.02, 1)
		bar := ui.Rect(x, body.Y+body.H-h, bw, h)
		c := color
		if i == hotIdx {
			c = mix(color, "#ffffff", 0.3)
			s.FillRoundRect(ui.Rect(bar.X, bar.Y, bar.W, body.Y+body.H-bar.Y), 6, fx(color, 0.10))
		}
		s.FillRoundRectGrad(bar, 6, ui.LinearGradient(bar.X, bar.Y, bar.X, bar.Y+bar.H,
			ui.Stop(0, mix(c, "#ffffff", 0.42)), ui.Stop(1, c)))
		if i == hotIdx {
			txt := fmt.Sprintf("%.0f", v*100)
			tw, _ := a.measure(txt, 11, 700)
			a.txt(bar.X+bar.W/2-tw/2, bar.Y-18, txt, 11, 700, p.ink)
		}
		if len(labels) > 0 && i < len(labels) {
			a.textMid(ui.Rect(bar.X-8, body.Y+body.H+2, bar.W+16, 18), labels[i], 10.5, 400, p.muted)
		}
	}
}

// donut 环形图（a0 从 -90° 起顺时针），中心显示总量。
func (a *app) donut(p pal, cx, cy, rad, width float32, vals []float32, colors []string, center, sub string) {
	s := a.surf
	total := float32(0)
	for _, v := range vals {
		total += v
	}
	if total <= 0 {
		return
	}
	s.Ring(cx, cy, rad, width, mix(p.border, p.card, 0.4))
	ang := float32(-90)
	for i, v := range vals {
		span := v / total * 360
		c := colors[i%len(colors)]
		s.Arc(cx, cy, rad, width, ang+1.2, ang+span-1.2, c)
		ang += span
	}
	a.textMid(ui.Rect(cx-rad*0.8, cy-16, rad*1.6, 22), center, 17, 700, p.ink)
	a.textMid(ui.Rect(cx-rad*0.8, cy+6, rad*1.6, 16), sub, 10.5, 400, p.muted)
}

// gauge 仪表盘：140°~400° 的开口环 + 指针值。
func (a *app) gauge(p pal, cx, cy, rad float32, v float64, title, value, color string) {
	s := a.surf
	v = math.Max(0, math.Min(1, v))
	s.Arc(cx, cy, rad, 9, 140, 400, mix(p.border, p.card, 0.3))
	s.Arc(cx, cy, rad, 9, 140, 140+260*float32(v), color)
	a.textMid(ui.Rect(cx-rad, cy-18, rad*2, 22), value, 16, 700, p.ink)
	a.textMid(ui.Rect(cx-rad, cy+4, rad*2, 16), title, 10.5, 400, p.muted)
}

// spark 迷你折线（统计卡里的趋势）。
func (a *app) spark(p pal, r ui.RectF, vals []float32, color string) {
	s := a.surf
	if len(vals) < 2 {
		return
	}
	pts := make([]ui.SurfacePoint, len(vals))
	for i, v := range vals {
		x := r.X + r.W*float32(i)/float32(len(vals)-1)
		y := r.Y + r.H*(1-clampF(v, 0, 1))
		pts[i] = ui.SurfacePoint{X: x, Y: y}
	}
	poly := make([]ui.SurfacePoint, 0, len(pts)+2)
	poly = append(poly, pts...)
	poly = append(poly, ui.SurfacePoint{X: r.X + r.W, Y: r.Y + r.H}, ui.SurfacePoint{X: r.X, Y: r.Y + r.H})
	s.FillPolygon(poly, fx(color, 0.18))
	s.Polyline(pts, 1.6, color)
}

// ---------------- 动画原语 ----------------

// particles 粒子：在卡片内按比例映射坐标并裁剪。
func (a *app) particles(p pal, r ui.RectF, color string) {
	s := a.surf
	sx, sy := r.W/560, r.H/300
	s.Clip(r, func() {
		for i, pt := range a.parts {
			c := fx(color, 0.35+0.45*float32(math.Abs(math.Sin(float64(i)*0.7))))
			x, y := r.X+pt.x*sx, r.Y+pt.y*sy
			s.FillCircle(x, y, pt.r, c)
			if i%9 == 0 {
				s.Line(x-pt.vx*0.35, y-pt.vy*0.35, x, y, 1, fx(color, 0.25))
			}
		}
	})
}

// waveChart 实时波形：填充面积 + 折线 + 头部亮点。
func (a *app) waveChart(p pal, r ui.RectF, vals []float32, color string) {
	s := a.surf
	n := len(vals)
	if n < 2 {
		return
	}
	pts := make([]ui.SurfacePoint, n)
	for i, v := range vals {
		pts[i] = ui.SurfacePoint{X: r.X + r.W*float32(i)/float32(n-1), Y: r.Y + r.H*(1-clampF(v, 0, 1))}
	}
	poly := make([]ui.SurfacePoint, 0, n+2)
	poly = append(poly, pts...)
	poly = append(poly, ui.SurfacePoint{X: r.X + r.W, Y: r.Y + r.H}, ui.SurfacePoint{X: r.X, Y: r.Y + r.H})
	s.FillPolygon(poly, fx(color, 0.20))
	s.Polyline(pts, 1.8, color)
	head := pts[n-1]
	s.FillCircle(head.X, head.Y, 3.2, color)
	s.FillCircle(head.X, head.Y, 7.5, fx(color, 0.22))
}

// spinner 旋转圆弧组（纯 CPU 的 loading）。
func (a *app) spinner(p pal, cx, cy, rad float32, color string) {
	s := a.surf
	base := float32(math.Mod(float64(a.t*260), 360))
	for i := 0; i < 3; i++ {
		s.Arc(cx, cy, rad-float32(i)*7, 4, base+float32(i)*120, base+float32(i)*120+92, fx(color, 0.85-float32(i)*0.25))
	}
}

// skeleton 骨架屏：底色 + 移动高光带。
func (a *app) skeleton(p pal, r ui.RectF) {
	s := a.surf
	s.FillRoundRect(r, 6, mix(p.card, p.border, 0.5))
	band := r.W * 0.45
	x := r.X - band + float32(math.Mod(float64(a.t*160), float64(r.W+band*2)))
	s.ClipRound(r, 6, func() {
		restore := s.Brush(ui.LinearGradient(x, 0, x+band, 0,
			ui.Stop(0, fx(p.ink, 0)), ui.Stop(0.5, fx(p.ink, 0.16)), ui.Stop(1, fx(p.ink, 0))))
		s.FillRect(r, "")
		restore()
	})
}
