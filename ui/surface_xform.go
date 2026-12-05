// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 的坐标变换：仿射矩阵栈（平移 / 旋转 / 缩放 / 斜切）。
//
//	st.Push().Rotate(30, 160, 90).Translate(10, 0)
//	st.FillRect(ui.Rect(120, 60, 80, 60), "#4c8dff")
//	st.Pop()
//
// 变换只作用于几何（点 / 线宽 / 半径），文字字形本身不跟着旋转（锚点会变换）。
// 圆角在旋转 + 非等比缩放下退化为直角多边形，需要精确圆角就改走 Path。

import (
	"image"
	"math"

	"github.com/2252688138/Guis/internal/gpu"
)

// surfaceXform 2D 仿射矩阵：x' = a*x + c*y + e，y' = b*x + d*y + f。
type surfaceXform struct{ a, b, c, d, e, f float32 }

// identityXform 恒等变换。
func identityXform() surfaceXform { return surfaceXform{a: 1, d: 1} }

// applyPt 应用变换。
func (m surfaceXform) applyPt(x, y float32) (float32, float32) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

// mul 复合：先应用 n，再应用 m。
func (m surfaceXform) mul(n surfaceXform) surfaceXform {
	return surfaceXform{
		a: m.a*n.a + m.c*n.b,
		b: m.b*n.a + m.d*n.b,
		c: m.a*n.c + m.c*n.d,
		d: m.b*n.c + m.d*n.d,
		e: m.a*n.e + m.c*n.f + m.e,
		f: m.b*n.e + m.d*n.f + m.f,
	}
}

// det 行列式。
func (m surfaceXform) det() float32 { return m.a*m.d - m.b*m.c }

// isIdentity 是否恒等（容差内）。
func (m surfaceXform) isIdentity() bool {
	const eps = 1e-6
	return sAbs(m.a-1) < eps && sAbs(m.b) < eps && sAbs(m.c) < eps && sAbs(m.d-1) < eps && sAbs(m.e) < eps && sAbs(m.f) < eps
}

// isAxis 是否轴对齐（无旋转 / 斜切）。
func (m surfaceXform) isAxis() bool { return sAbs(m.b) < 1e-6 && sAbs(m.c) < 1e-6 }

// isSimilar 是否相似变换（旋转 + 等比缩放，圆仍是圆）。
func (m surfaceXform) isSimilar() bool {
	const eps = 1e-6
	return sAbs(m.a-m.d) < eps && sAbs(m.b+m.c) < eps
}

// xfScale 变换对长度的影响（面积行列式的平方根）。
func (s *Surface) xfScale() float32 {
	if !s.xSet {
		return 1
	}
	d := sAbs(s.xf.det())
	if d <= 1e-9 {
		return 1
	}
	return float32(math.Sqrt(float64(d)))
}

// mapPt 逻辑点 → 设备像素（含当前变换）。
func (s *Surface) mapPt(x, y float32) SurfacePoint {
	if s.xSet {
		x, y = s.xf.applyPt(x, y)
	}
	return SurfacePoint{X: x * s.scale, Y: y * s.scale}
}

// ---------- 变换栈 ----------

// apply 复合一个变换（新变换叠加在现有变换之后）。
func (s *Surface) applyXform(m surfaceXform) *Surface {
	if !s.xSet {
		s.xf = m
	} else {
		s.xf = m.mul(s.xf)
	}
	s.xSet = !s.xf.isIdentity()
	return s
}

// Push 保存当前变换（配合 Pop）。注意：恒等状态下必须存 identity，
// 否则 s.xf 的零值矩阵会被 Pop 恢复成 “全部画到原点”。
func (s *Surface) Push() *Surface {
	if s.xSet {
		s.xfStack = append(s.xfStack, s.xf)
	} else {
		s.xfStack = append(s.xfStack, identityXform())
	}
	return s
}

// Pop 恢复上一级变换。
func (s *Surface) Pop() *Surface {
	if n := len(s.xfStack); n > 0 {
		s.xf = s.xfStack[n-1]
		s.xfStack = s.xfStack[:n-1]
		s.xSet = !s.xf.isIdentity()
	}
	return s
}

// ResetTransform 清空变换栈并回到恒等。
func (s *Surface) ResetTransform() *Surface {
	s.xf = identityXform()
	s.xSet = false
	s.xfStack = s.xfStack[:0]
	return s
}

// Translate 平移。
func (s *Surface) Translate(dx, dy float32) *Surface {
	return s.applyXform(surfaceXform{a: 1, d: 1, e: dx, f: dy})
}

// Rotate 绕 (cx,cy) 旋转 deg 度（顺时针，y 轴向下）。
func (s *Surface) Rotate(deg, cx, cy float32) *Surface {
	rad := float64(deg) * math.Pi / 180
	cs, sn := float32(math.Cos(rad)), float32(math.Sin(rad))
	m := surfaceXform{a: cs, b: sn, c: -sn, d: cs}
	m.e = cx - (cs*cx - sn*cy)
	m.f = cy - (sn*cx + cs*cy)
	return s.applyXform(m)
}

// ScaleBy 以 (cx,cy) 为原点缩放（注意与只读的 Scale() 倍率接口区分）。
func (s *Surface) ScaleBy(sx, sy, cx, cy float32) *Surface {
	m := surfaceXform{a: sx, d: sy}
	m.e = cx - sx*cx
	m.f = cy - sy*cy
	return s.applyXform(m)
}

// Skew 斜切（kx/ky 为弧度）。
func (s *Surface) Skew(kx, ky float32) *Surface {
	return s.applyXform(surfaceXform{a: 1, b: float32(math.Tan(float64(ky))), c: float32(math.Tan(float64(kx))), d: 1})
}

// Matrix 当前变换矩阵（a,b,c,d,e,f）。
func (s *Surface) Matrix() (a, b, c, d, e, f float32) {
	m := s.xf
	if !s.xSet {
		m = identityXform()
	}
	return m.a, m.b, m.c, m.d, m.e, m.f
}

// ---------- 变换感知的图元实现 ----------

// rectX 矩形（rad>0 圆角）；stroke=true 描边。轴对齐变换走矩形快路径，
// 旋转 / 斜切时退化为四边形多边形。
func (s *Surface) rectX(r RectF, rad, width float32, p gpu.Paint, stroke bool) {
	if stroke && s.dashOn() {
		s.dashPolylines(roundRectPolyline(r, rad), true, width, p)
		return
	}
	if !s.xSet {
		switch {
		case stroke:
			if rad > 0 {
				s.buf.strokeRound(s.dx(r.X), s.dy(r.Y), s.dx(r.X+r.W), s.dy(r.Y+r.H), s.dw(rad), s.dw(width), p)
			} else {
				s.buf.strokeRect(s.dx(r.X), s.dy(r.Y), s.dx(r.X+r.W), s.dy(r.Y+r.H), s.dw(width), p)
			}
		case rad > 0:
			s.buf.roundFill(s.dx(r.X), s.dy(r.Y), s.dx(r.X+r.W), s.dy(r.Y+r.H), s.dw(rad), p)
		default:
			s.buf.fillRect(s.dx(r.X), s.dy(r.Y), s.dx(r.X+r.W), s.dy(r.Y+r.H), p)
		}
		return
	}
	if s.xf.isAxis() {
		x0, y0 := s.xf.applyPt(r.X, r.Y)
		x1, y1 := s.xf.applyPt(r.X+r.W, r.Y+r.H)
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		if y0 > y1 {
			y0, y1 = y1, y0
		}
		k := s.xfScale()
		dx0, dy0 := x0*s.scale, y0*s.scale
		dx1, dy1 := x1*s.scale, y1*s.scale
		switch {
		case stroke:
			if rad > 0 {
				s.buf.strokeRound(dx0, dy0, dx1, dy1, s.dw(rad)*k, s.dw(width)*k, p)
			} else {
				s.buf.strokeRect(dx0, dy0, dx1, dy1, s.dw(width)*k, p)
			}
		case rad > 0:
			s.buf.roundFill(dx0, dy0, dx1, dy1, s.dw(rad)*k, p)
		default:
			s.buf.fillRect(dx0, dy0, dx1, dy1, p)
		}
		return
	}
	pts := s.devPoints([]SurfacePoint{
		{X: r.X, Y: r.Y},
		{X: r.X + r.W, Y: r.Y},
		{X: r.X + r.W, Y: r.Y + r.H},
		{X: r.X, Y: r.Y + r.H},
	})
	if stroke {
		s.buf.strokePoly(pts, s.dw(width)*s.xfScale(), true, p)
		return
	}
	s.buf.fillPoly(pts, p)
}

// lineX 线段（跟随变换；线宽按变换缩放）。
func (s *Surface) lineX(x0, y0, x1, y1, width float32, p gpu.Paint) {
	if s.dashOn() {
		s.dashPolylines([]SurfacePoint{{X: x0, Y: y0}, {X: x1, Y: y1}}, false, width, p)
		return
	}
	a, b := s.mapPt(x0, y0), s.mapPt(x1, y1)
	w := s.dw(width)
	if s.xSet {
		w *= s.xfScale()
	}
	s.buf.line(a.X, a.Y, b.X, b.Y, w, p)
}

// circleX 圆（stroke=true 描边）：相似变换下仍是圆，否则多边形近似。
func (s *Surface) circleX(cx, cy, r, width float32, p gpu.Paint, stroke bool) {
	if stroke && s.dashOn() {
		s.dashPolylines(circlePolyline(cx, cy, r, 72), true, width, p)
		return
	}
	if !s.xSet || s.xf.isSimilar() {
		c := s.mapPt(cx, cy)
		k := s.xfScale()
		rr := s.dw(r) * k
		if stroke {
			s.buf.ring(c.X, c.Y, rr, s.dw(width)*k, p)
		} else {
			s.buf.disc(c.X, c.Y, rr, p)
		}
		return
	}
	const seg = 64
	pts := make([]SurfacePoint, seg)
	for i := 0; i < seg; i++ {
		ang := 2 * math.Pi * float64(i) / seg
		pts[i] = SurfacePoint{X: cx + r*float32(math.Cos(ang)), Y: cy + r*float32(math.Sin(ang))}
	}
	dev := s.devPoints(pts)
	if stroke {
		s.buf.strokePoly(dev, s.dw(width)*s.xfScale(), true, p)
		return
	}
	s.buf.fillPoly(dev, p)
}

// arcX 圆弧（a0 起始角 / sweep 扫过角，弧度）。
func (s *Surface) arcX(cx, cy, r, width, a0, sweep float32, p gpu.Paint) {
	if s.dashOn() {
		seg := int(math.Ceil(float64(sAbs(sweep)) / (math.Pi / 32)))
		if seg < 2 {
			seg = 2
		}
		pts := make([]SurfacePoint, seg+1)
		for i := 0; i <= seg; i++ {
			ang := a0 + sweep*float32(i)/float32(seg)
			pts[i] = SurfacePoint{X: cx + r*float32(math.Cos(float64(ang))), Y: cy + r*float32(math.Sin(float64(ang)))}
		}
		s.dashPolylines(pts, false, width, p)
		return
	}
	if !s.xSet {
		s.buf.arc(s.dx(cx), s.dy(cy), s.dw(r), s.dw(width), a0, sweep, p)
		return
	}
	seg := int(math.Ceil(float64(sAbs(sweep)) / (math.Pi / 32)))
	if seg < 2 {
		seg = 2
	}
	pts := make([]SurfacePoint, seg+1)
	for i := 0; i <= seg; i++ {
		ang := a0 + sweep*float32(i)/float32(seg)
		pts[i] = SurfacePoint{X: cx + r*float32(math.Cos(float64(ang))), Y: cy + r*float32(math.Sin(float64(ang)))}
	}
	s.buf.strokePoly(s.devPoints(pts), s.dw(width)*s.xfScale(), false, p)
}

// imageX 变换感知的图片绘制；返回 true 表示已经画过。
// 轴对齐变换走矩形快路径；旋转 / 斜切按变换后的包围盒绘制（不旋转位图）。
func (s *Surface) imageX(src image.Image, dst RectF, opt SurfaceImageOpt, op float32) bool {
	if !s.xSet {
		return false
	}
	if s.xf.isAxis() {
		x0, y0 := s.xf.applyPt(dst.X, dst.Y)
		x1, y1 := s.xf.applyPt(dst.X+dst.W, dst.Y+dst.H)
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		if y0 > y1 {
			y0, y1 = y1, y0
		}
		srcRect := surfaceClip{}
		if !opt.Src.Empty() {
			srcRect = surfaceClip{opt.Src.X, opt.Src.Y, opt.Src.X + opt.Src.W, opt.Src.Y + opt.Src.H}
		}
		s.buf.drawImage(src, surfaceClip{x0 * s.scale, y0 * s.scale, x1 * s.scale, y1 * s.scale}, srcRect, op, opt.Smooth)
		return true
	}
	// 旋转：取变换后四点的包围盒
	pts := []SurfacePoint{
		{X: dst.X, Y: dst.Y}, {X: dst.X + dst.W, Y: dst.Y},
		{X: dst.X + dst.W, Y: dst.Y + dst.H}, {X: dst.X, Y: dst.Y + dst.H},
	}
	minX, minY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	maxX, maxY := -float32(math.MaxFloat32), -float32(math.MaxFloat32)
	for _, pt := range pts {
		dev := s.mapPt(pt.X, pt.Y)
		minX = minf(minX, dev.X)
		minY = minf(minY, dev.Y)
		maxX = maxf(maxX, dev.X)
		maxY = maxf(maxY, dev.Y)
	}
	srcRect := surfaceClip{}
	if !opt.Src.Empty() {
		srcRect = surfaceClip{opt.Src.X, opt.Src.Y, opt.Src.X + opt.Src.W, opt.Src.Y + opt.Src.H}
	}
	s.buf.drawImage(src, surfaceClip{minX, minY, maxX, maxY}, srcRect, op, opt.Smooth)
	return true
}
