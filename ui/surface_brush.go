// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 的视觉质感能力：渐变画笔（线性 / 径向 / 角度）、软阴影、区域模糊、圆角裁剪。
//
// 渐变走「画笔状态」而不是每个图元各开一份实现：设置画笔后，rect / round / circle /
// polygon / path / text 全部按像素位置取色，图元代码零改动。
//
//	g := ui.LinearGradient(0, 0, 320, 0, ui.Stop(0, "#4c8dff"), ui.Stop(1, "#a855f7"))
//	defer st.Brush(g)()          // 之后所有填充都用这个渐变
//	st.FillRoundRect(ui.Rect(0, 0, 320, 120), 16, "#fff") // 颜色被画笔覆盖

import (
	"math"
	"sort"

	"github.com/2252688138/Guis/internal/gpu"
)

// 渐变类型（SurfaceGradient.Kind）。
const (
	SurfaceGradLinear = 0
	SurfaceGradRadial = 1
	SurfaceGradConic  = 2
)

// SurfaceStop 渐变色标（Pos 0~1，Color 支持 #RGB / #RRGGBB / #RRGGBBAA / 主题色名）。
type SurfaceStop struct {
	Pos   float32
	Color string
}

// Stop 构造色标（简写）。
func Stop(pos float32, color string) SurfaceStop { return SurfaceStop{Pos: pos, Color: color} }

// SurfaceGradient 渐变画笔（坐标是逻辑像素，跟随 Surface 的 Scale）。
type SurfaceGradient struct {
	kind int

	// 线性：起点 → 终点；径向：圆心 + 半径；角度：圆心 + 起始角（弧度）。
	x0, y0, x1, y1 float32
	r              float32
	angle          float32

	stops  []SurfaceStop
	parsed []surfaceStopColor
}

type surfaceStopColor struct {
	pos float32
	p   gpu.Paint
}

// LinearGradient 线性渐变：(x0,y0) → (x1,y1)。
func LinearGradient(x0, y0, x1, y1 float32, stops ...SurfaceStop) *SurfaceGradient {
	return &SurfaceGradient{kind: SurfaceGradLinear, x0: x0, y0: y0, x1: x1, y1: y1, stops: stops}
}

// RadialGradient 径向渐变：圆心 + 半径。
func RadialGradient(cx, cy, r float32, stops ...SurfaceStop) *SurfaceGradient {
	return &SurfaceGradient{kind: SurfaceGradRadial, x0: cx, y0: cy, r: r, stops: stops}
}

// ConicGradient 角度渐变：圆心 + 起始角（弧度，0 = 正右方向）。
func ConicGradient(cx, cy, angle float32, stops ...SurfaceStop) *SurfaceGradient {
	return &SurfaceGradient{kind: SurfaceGradConic, x0: cx, y0: cy, angle: angle, stops: stops}
}

// Kind 渐变类型。
func (g *SurfaceGradient) Kind() int {
	if g == nil {
		return SurfaceGradLinear
	}
	return g.kind
}

// surfaceParse 解析并排序色标（首次使用时缓存）。
func (g *SurfaceGradient) surfaceParse() {
	if g == nil || g.parsed != nil || len(g.stops) == 0 {
		return
	}
	out := make([]surfaceStopColor, 0, len(g.stops))
	for _, st := range g.stops {
		pos := st.Pos
		if pos < 0 {
			pos = 0
		}
		if pos > 1 {
			pos = 1
		}
		out = append(out, surfaceStopColor{pos: pos, p: parseColor(st.Color)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].pos < out[j].pos })
	g.parsed = out
}

// surfaceColorAt 取位置 t（0~1）的插值颜色。
func (g *SurfaceGradient) surfaceColorAt(t float32) gpu.Paint {
	g.surfaceParse()
	n := len(g.parsed)
	if n == 0 {
		return gpu.Paint{R: 1, G: 1, B: 1, A: 1}
	}
	if t <= g.parsed[0].pos {
		return g.parsed[0].p
	}
	if t >= g.parsed[n-1].pos {
		return g.parsed[n-1].p
	}
	for i := 1; i < n; i++ {
		b := g.parsed[i]
		if t > b.pos {
			continue
		}
		a := g.parsed[i-1]
		span := b.pos - a.pos
		if span <= 0 {
			return b.p
		}
		k := (t - a.pos) / span
		return gpu.Paint{
			R: a.p.R + (b.p.R-a.p.R)*k,
			G: a.p.G + (b.p.G-a.p.G)*k,
			B: a.p.B + (b.p.B-a.p.B)*k,
			A: a.p.A + (b.p.A-a.p.A)*k,
		}
	}
	return g.parsed[n-1].p
}

// surfaceShade 画笔状态：把像素坐标映射到渐变空间取色。
type surfaceShade struct {
	grad  *SurfaceGradient
	scale float32
}

// at 取像素 (x,y) 的颜色（像素取中心点，再换算回逻辑坐标）。
func (sh *surfaceShade) at(x, y int) gpu.Paint {
	if sh == nil || sh.grad == nil {
		return gpu.Paint{}
	}
	g := sh.grad
	sc := sh.scale
	if sc <= 0 {
		sc = 1
	}
	px := (float32(x) + 0.5) / sc
	py := (float32(y) + 0.5) / sc
	var t float32
	switch g.kind {
	case SurfaceGradRadial:
		r := g.r
		if r <= 0 {
			return g.surfaceColorAt(1)
		}
		dx, dy := float64(px-g.x0), float64(py-g.y0)
		t = float32(math.Sqrt(dx*dx+dy*dy)) / r
	case SurfaceGradConic:
		ang := float32(math.Atan2(float64(py-g.y0), float64(px-g.x0)))
		tw := float32(2 * math.Pi)
		t = (ang - g.angle) / tw
		for t < 0 {
			t += 1
		}
		t -= float32(math.Floor(float64(t)))
	default:
		dx, dy := g.x1-g.x0, g.y1-g.y0
		if l2 := dx*dx + dy*dy; l2 <= 1e-9 {
			t = 0
		} else {
			t = ((px-g.x0)*dx + (py-g.y0)*dy) / l2
		}
	}
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return g.surfaceColorAt(t)
}

// surfaceGradBase 渐变绘制时的占位颜色（画笔负责真正的颜色，只保留不透明度基线）。
var surfaceGradBase = gpu.Paint{R: 1, G: 1, B: 1, A: 1}

// Brush 设置渐变画笔，返回恢复函数（配合 defer 使用）：defer st.Brush(g)()。
// 传 nil 表示恢复纯色绘制。画笔只影响之后的绘制，不影响已画内容。
func (s *Surface) Brush(g *SurfaceGradient) func() {
	s.ensure()
	prev := s.buf.shade
	if g == nil {
		s.buf.shade = nil
	} else {
		s.buf.shade = &surfaceShade{grad: g, scale: s.scale}
	}
	return func() { s.buf.shade = prev }
}

// FillRectGrad 渐变填充矩形。
func (s *Surface) FillRectGrad(r RectF, g *SurfaceGradient) {
	defer s.Brush(g)()
	s.FillRect(r, "")
}

// FillRoundRectGrad 渐变填充圆角矩形。
func (s *Surface) FillRoundRectGrad(r RectF, radius float32, g *SurfaceGradient) {
	defer s.Brush(g)()
	s.FillRoundRect(r, radius, "")
}

// FillCircleGrad 渐变填充圆。
func (s *Surface) FillCircleGrad(cx, cy, r float32, g *SurfaceGradient) {
	defer s.Brush(g)()
	s.FillCircle(cx, cy, r, "")
}

// FillPolygonGrad 渐变填充多边形。
func (s *Surface) FillPolygonGrad(pts []SurfacePoint, g *SurfaceGradient) {
	defer s.Brush(g)()
	s.FillPolygon(pts, "")
}

// FillPathGrad 渐变填充路径。
func (s *Surface) FillPathGrad(fn func(p *SurfacePath), g *SurfaceGradient) {
	defer s.Brush(g)()
	s.Path(fn, SurfacePathOpt{Fill: ""})
}

// ---------- 软阴影 / 区域模糊 / 圆角裁剪 ----------

// Shadow 画圆角矩形的软阴影（r 为卡片矩形，radius 为圆角，blur 为模糊半径，
// dx/dy 为偏移，color 一般带透明度，如 "#00000055"）。
func (s *Surface) Shadow(r RectF, radius, blur, dx, dy float32, color string) {
	s.ensure()
	p := parseColor(color)
	if p.A <= 0 {
		return
	}
	s.buf.shadowRound(
		s.dx(r.X+dx), s.dy(r.Y+dy), s.dx(r.X+dx+r.W), s.dy(r.Y+dy+r.H),
		s.dw(radius), s.dw(blur), p,
	)
}

// Blur 盒式模糊一块区域（像素半径 radius，1~3 之间即可得到柔和效果）。
// 用于「毛玻璃 / 发光 / 拖影」这类后处理，模糊结束会标记脏区。
func (s *Surface) Blur(r RectF, radius int) {
	s.ensure()
	if radius <= 0 {
		return
	}
	s.buf.boxBlur(s.devInt(r.X), s.devInt(r.Y), s.devInt(r.X+r.W), s.devInt(r.Y+r.H), radius)
}

// devInt 逻辑坐标 → 设备像素整数。
func (s *Surface) devInt(v float32) int { return int(math.Round(float64(s.dw(v)))) }

// ClipRound 圆角裁剪：fn 内绘制的内容按圆角矩形裁剪（抗锯齿），可与 Clip 嵌套。
func (s *Surface) ClipRound(r RectF, radius float32, fn func()) {
	s.ensure()
	if fn == nil {
		return
	}
	c := surfaceClip{s.dx(r.X), s.dy(r.Y), s.dx(r.X + r.W), s.dy(r.Y + r.H)}
	s.buf.pushClipRound(c, s.dw(radius))
	defer s.buf.popClip()
	fn()
}

// shadowRound 圆角矩形的软阴影（SDF 软边，按 smoothstep 衰减）。
func (b *surfaceBuf) shadowRound(x0, y0, x1, y1, rad, blur float32, p gpu.Paint) {
	if b == nil || p.A <= 0 {
		return
	}
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	if x1 <= x0 || y1 <= y0 {
		return
	}
	if blur <= 0 {
		b.roundFill(x0, y0, x1, y1, rad, p)
		return
	}
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hx, hy := (x1-x0)/2, (y1-y0)/2
	if rad > minf(hx, hy) {
		rad = minf(hx, hy)
	}
	pad := blur + 1
	// 内区快填：距边界超过 blur 的“腰身”区域不需要 SDF 与 smoothstep，
	// 先用实心圆角矩形铺一层，再让下面的逐像素循环只处理外圈柔边带。
	// 面积大时收益很明显（大卡片的阴影 85% 以上像素都落在内区）。
	ix0 := cx - hx + rad + blur
	ix1 := cx + hx - rad - blur
	iy0 := cy - hy + rad + blur
	iy1 := cy + hy - rad - blur
	if ix1 > ix0 && iy1 > iy0 {
		b.roundFill(ix0, iy0, ix1, iy1, 0, p)
	}
	xa := int(math.Floor(float64(x0 - pad)))
	xb := int(math.Ceil(float64(x1 + pad)))
	ya := int(math.Floor(float64(y0 - pad)))
	yb := int(math.Ceil(float64(y1 + pad)))
	for y := ya; y <= yb; y++ {
		if y < 0 || y >= b.h {
			continue
		}
		py := float32(y) + 0.5
		for x := xa; x <= xb; x++ {
			if x < 0 || x >= b.w {
				continue
			}
			px := float32(x) + 0.5
			if ix1 > ix0 && iy1 > iy0 && px > ix0 && px < ix1 && py > iy0 && py < iy1 {
				continue // 内区已由 roundFill 铺过，不必再算 SDF
			}
			d := sdRoundRect(px, py, cx, cy, hx, hy, rad)
			if d >= blur {
				continue
			}
			t := (d + blur) / (2 * blur)
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
			cov := 1 - (t * t * (3 - 2*t)) // smoothstep 反向：内部 1，外部 0
			if cov > 0 {
				b.blend(x, y, p, cov)
			}
		}
	}
}

// boxBlur 对 [x0,x1)×[y0,y1) 做盒式模糊（水平 + 垂直两趟滑动窗口）。
func (b *surfaceBuf) boxBlur(x0, y0, x1, y1, radius int) {
	if b == nil || radius <= 0 {
		return
	}
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > b.w {
		x1 = b.w
	}
	if y1 > b.h {
		y1 = b.h
	}
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 {
		return
	}
	if radius > w {
		radius = w
	}
	if radius > h {
		radius = h
	}
	if radius <= 0 {
		return
	}
	reg := make([]float32, w*h*4)
	for y := 0; y < h; y++ {
		src := ((y0+y)*b.w + x0) * 4
		dst := y * w * 4
		for i := 0; i < w*4; i++ {
			reg[dst+i] = float32(b.pix[src+i])
		}
	}
	win := float32(2*radius + 1)
	tmp := make([]float32, w*h*4)
	// 水平一趟
	for y := 0; y < h; y++ {
		var sum [4]float32
		for k := -radius; k <= radius; k++ {
			xx := k
			if xx < 0 {
				xx = 0
			} else if xx >= w {
				xx = w - 1
			}
			o := (y*w + xx) * 4
			for c := 0; c < 4; c++ {
				sum[c] += reg[o+c]
			}
		}
		for x := 0; x < w; x++ {
			o := (y*w + x) * 4
			for c := 0; c < 4; c++ {
				tmp[o+c] = sum[c] / win
			}
			ax := x + radius + 1
			if ax >= w {
				ax = w - 1
			}
			sx := x - radius
			if sx < 0 {
				sx = 0
			}
			ao := (y*w + ax) * 4
			so := (y*w + sx) * 4
			for c := 0; c < 4; c++ {
				sum[c] += reg[ao+c] - reg[so+c]
			}
		}
	}
	// 垂直一趟（直接写回像素）
	for x := 0; x < w; x++ {
		var sum [4]float32
		for k := -radius; k <= radius; k++ {
			yy := k
			if yy < 0 {
				yy = 0
			} else if yy >= h {
				yy = h - 1
			}
			o := (yy*w + x) * 4
			for c := 0; c < 4; c++ {
				sum[c] += tmp[o+c]
			}
		}
		for y := 0; y < h; y++ {
			dst := ((y0+y)*b.w + x0 + x) * 4
			for c := 0; c < 4; c++ {
				v := sum[c] / win
				if v < 0 {
					v = 0
				} else if v > 255 {
					v = 255
				}
				b.pix[dst+c] = byte(v + 0.5)
			}
			ay := y + radius + 1
			if ay >= h {
				ay = h - 1
			}
			sy := y - radius
			if sy < 0 {
				sy = 0
			}
			ao := (ay*w + x) * 4
			so := (sy*w + x) * 4
			for c := 0; c < 4; c++ {
				sum[c] += tmp[ao+c] - tmp[so+c]
			}
		}
	}
	if x0 < b.dirty[0] {
		b.dirty[0] = x0
	}
	if y0 < b.dirty[1] {
		b.dirty[1] = y0
	}
	if x1 > b.dirty[2] {
		b.dirty[2] = x1
	}
	if y1 > b.dirty[3] {
		b.dirty[3] = y1
	}
}
