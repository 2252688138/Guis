// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 的交互：把节点级鼠标事件换算成画布内的逻辑坐标，交给业务回调。
//
//	st.OnClick(func(p ui.SurfacePoint) { st2 := p }).OnHover(func(p ui.SurfacePoint, inside bool) {})
//	st.OnDrag(func(p ui.SurfacePoint, dx, dy float32) {})
//	st.HitShape(func(x, y float32) bool { return x*x+y*y < 40*40 })  // 只命中圆内
//
// 坐标换算按最近一帧的实际绘制尺寸做比例缩放（Style.Width 与画布逻辑宽不一致时也正确）。

// OnClick 面内点击回调（坐标已换算成 Surface 逻辑像素）。
func (s *Surface) OnClick(fn func(p SurfacePoint)) *Surface { s.onClick = fn; return s }

// OnHover 面内悬停回调：鼠标停留期间每帧一次，inside 表示是否命中 HitShape。
func (s *Surface) OnHover(fn func(p SurfacePoint, inside bool)) *Surface { s.onHover = fn; return s }

// OnDrag 面内拖动回调：p 为当前坐标，dx/dy 为相对上一次的增量。
func (s *Surface) OnDrag(fn func(p SurfacePoint, dx, dy float32)) *Surface { s.onDrag = fn; return s }

// HitShape 自定义命中形状（逻辑坐标，返回 false 时忽略点击 / 悬停）。
func (s *Surface) HitShape(fn func(x, y float32) bool) *Surface { s.hitFn = fn; return s }

// Hit 判断逻辑坐标点是否命中（默认整块画布都命中，可用 HitShape 收窄）。
func (s *Surface) Hit(x, y float32) bool {
	if x < 0 || y < 0 || x > float32(s.w) || y > float32(s.h) {
		return false
	}
	if s.hitFn != nil {
		return s.hitFn(x, y)
	}
	return true
}

// setView 记录最近一帧的绘制区域（供节点坐标 → 画布坐标换算）。
func (s *Surface) setView(w, h, padX, padY float32) {
	s.viewW, s.viewH = w, h
	s.padX, s.padY = padX, padY
}

// localPoint 节点内坐标 → 画布逻辑坐标。
func (s *Surface) localPoint(x, y float32) SurfacePoint {
	x -= s.padX
	y -= s.padY
	vw, vh := s.viewW, s.viewH
	if vw <= 0 {
		vw = float32(s.w)
	}
	if vh <= 0 {
		vh = float32(s.h)
	}
	sx, sy := float32(s.w)/vw, float32(s.h)/vh
	return SurfacePoint{X: x * sx, Y: y * sy}
}

// syncInput 把面内回调桥接到节点级事件（业务自己挂了节点回调时不覆盖）。
func (s *Surface) syncInput(n *Node) {
	if n == nil {
		return
	}
	if s.onClick != nil && n.OnClickAt == nil {
		n.OnClickAt = func(x, y float32) {
			p := s.localPoint(x, y)
			if s.Hit(p.X, p.Y) {
				s.onClick(p)
			}
		}
	}
	if s.onHover != nil && n.OnHoverAt == nil {
		n.OnHoverAt = func(x, y float32) {
			p := s.localPoint(x, y)
			s.onHover(p, s.Hit(p.X, p.Y))
		}
	}
	if s.onDrag != nil && n.OnDrag == nil {
		var last SurfacePoint
		started := false
		n.OnDrag = func(x, y float32) {
			p := s.localPoint(x, y)
			if !started {
				last, started = p, true
				return
			}
			s.onDrag(p, p.X-last.X, p.Y-last.Y)
			last = p
		}
	}
}
