// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 的虚线：设一次模式，之后所有描边（线 / 矩形 / 圆 / 弧 / 路径）自动虚化。
//
//	st.SetDash(6, 4)              // 6 实 4 空（逻辑像素）
//	st.StrokeRoundRect(r, 12, 1.5, "#4c8dff")
//	st.SetDash()                  // 恢复实线

import (
	"math"

	"github.com/2252688138/Guis/internal/gpu"
)

// SetDash 设置虚线模式（实、空、实、空…，逻辑像素）；不传参数或全为 0 表示恢复实线。
func (s *Surface) SetDash(pattern ...float32) *Surface {
	if len(pattern) == 0 {
		s.dash = nil
		return s
	}
	keep := make([]float32, 0, len(pattern))
	for _, v := range pattern {
		if v > 0 {
			keep = append(keep, v)
		}
	}
	// 奇数长度补成偶数，保证 实/空 严格交替。
	if len(keep) > 0 && len(keep)%2 == 1 {
		keep = append(keep, keep[len(keep)-1])
	}
	s.dash = keep
	return s
}

// Dash 当前虚线模式（只读）。
func (s *Surface) Dash() []float32 { return s.dash }

// dashOn 是否处于虚线模式。
func (s *Surface) dashOn() bool { return len(s.dash) >= 2 }

// dashPolylines 按当前虚线模式描边一条折线（pts 为逻辑坐标）。
func (s *Surface) dashPolylines(pts []SurfacePoint, closed bool, width float32, p gpu.Paint) {
	if len(pts) < 2 {
		return
	}
	w := s.dw(width)
	if s.xSet {
		w *= s.xfScale()
	}
	if !s.dashOn() {
		s.buf.strokePoly(s.devPoints(pts), w, closed, p)
		return
	}
	for _, seg := range surfaceDashSplit(pts, closed, s.dash) {
		s.buf.strokePoly(s.devPoints(seg), w, false, p)
	}
}

// surfaceDashSplit 把折线按虚线模式拆成若干「实线」子折线。
func surfaceDashSplit(pts []SurfacePoint, closed bool, pattern []float32) [][]SurfacePoint {
	if len(pts) < 2 || len(pattern) < 2 {
		return [][]SurfacePoint{pts}
	}
	seq := pts
	if closed {
		seq = make([]SurfacePoint, 0, len(pts)+1)
		seq = append(seq, pts...)
		seq = append(seq, pts[0])
	}
	out := make([][]SurfacePoint, 0, 8)
	idx := 0
	remain := pattern[0]
	on := true
	var cur []SurfacePoint
	if on {
		cur = append(cur, seq[0])
	}
	for i := 0; i+1 < len(seq); i++ {
		x0, y0 := seq[i].X, seq[i].Y
		x1, y1 := seq[i+1].X, seq[i+1].Y
		segLen := float32(math.Hypot(float64(x1-x0), float64(y1-y0)))
		if segLen <= 1e-6 {
			continue
		}
		t := float32(0)
		for segLen-t > 1e-6 {
			step := remain
			if step > segLen-t {
				step = segLen - t
			}
			t += step
			remain -= step
			if on {
				k := t / segLen
				cur = append(cur, SurfacePoint{X: x0 + (x1-x0)*k, Y: y0 + (y1-y0)*k})
			}
			if remain <= 1e-6 {
				if on && len(cur) >= 2 {
					out = append(out, cur)
				}
				cur = nil
				on = !on
				idx = (idx + 1) % len(pattern)
				remain = pattern[idx]
				if on {
					k := t / segLen
					cur = append(cur, SurfacePoint{X: x0 + (x1-x0)*k, Y: y0 + (y1-y0)*k})
				}
			}
		}
	}
	if on && len(cur) >= 2 {
		out = append(out, cur)
	}
	return out
}

// circlePolyline 圆的多边形近似（逻辑坐标），供虚线描边使用。
func circlePolyline(cx, cy, r float32, seg int) []SurfacePoint {
	if seg < 8 {
		seg = 8
	}
	pts := make([]SurfacePoint, seg)
	for i := 0; i < seg; i++ {
		ang := 2 * math.Pi * float64(i) / float64(seg)
		pts[i] = SurfacePoint{X: cx + r*float32(math.Cos(ang)), Y: cy + r*float32(math.Sin(ang))}
	}
	return pts
}

// rectPolyline 矩形的 4 点闭环（逻辑坐标）。
func rectPolyline(r RectF) []SurfacePoint {
	return []SurfacePoint{
		{X: r.X, Y: r.Y},
		{X: r.X + r.W, Y: r.Y},
		{X: r.X + r.W, Y: r.Y + r.H},
		{X: r.X, Y: r.Y + r.H},
	}
}

// roundRectPolyline 圆角矩形的闭环多边形近似（逻辑坐标）。
func roundRectPolyline(r RectF, rad float32) []SurfacePoint {
	if rad <= 0 {
		return rectPolyline(r)
	}
	if rad > minf(r.W/2, r.H/2) {
		rad = minf(r.W/2, r.H/2)
	}
	const seg = 6
	pts := make([]SurfacePoint, 0, seg*4+4)
	corners := [4][3]float64{
		{float64(r.X + r.W - rad), float64(r.Y + rad), -math.Pi / 2},
		{float64(r.X + r.W - rad), float64(r.Y + r.H - rad), 0},
		{float64(r.X + rad), float64(r.Y + r.H - rad), math.Pi / 2},
		{float64(r.X + rad), float64(r.Y + rad), math.Pi},
	}
	for _, c := range corners {
		for i := 0; i <= seg; i++ {
			a := c[2] + math.Pi/2*float64(i)/seg
			pts = append(pts, SurfacePoint{
				X: float32(c[0]) + rad*float32(math.Cos(a)),
				Y: float32(c[1]) + rad*float32(math.Sin(a)),
			})
		}
	}
	return pts
}

// dashDev 虚线模式的设备像素版本。
func (s *Surface) dashDev() []float32 {
	if len(s.dash) == 0 {
		return nil
	}
	out := make([]float32, len(s.dash))
	for i, v := range s.dash {
		out[i] = s.dw(v)
	}
	return out
}

// dashPolylinesDev 设备像素坐标的虚线描边（Path 这类已换算过的路径用）。
func (s *Surface) dashPolylinesDev(pts []SurfacePoint, closed bool, devW float32, p gpu.Paint) {
	if len(pts) < 2 {
		return
	}
	if !s.dashOn() {
		s.buf.strokePoly(pts, devW, closed, p)
		return
	}
	for _, seg := range surfaceDashSplit(pts, closed, s.dashDev()) {
		s.buf.strokePoly(seg, devW, false, p)
	}
}
