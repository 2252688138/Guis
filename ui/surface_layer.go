// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 的图层与九宫格：把「画一次、贴多帧」的重内容缓存成离屏子面，
// 以及按九宫格拉伸图片（圆角卡片 / 按钮底图不糊）。
//
//	l := st.Layer("card", 240, 96)       // 同 key 复用同一块离屏缓冲
//	l.BeginFrame()                        // 只在数据变化时重画
//	l.Shadow(...); l.FillRoundRect(...); l.Text(...)
//	l.EndFrame()
//	st.DrawLayer(l, ui.Rect(20, 20, 240, 96), ui.SurfaceImageOpt{})

import (
	"image"
)

// Layer 取得（或创建）一块离屏子面：同 key 复用、尺寸变化自动重建。
// 子面与父面共享 Scale 与默认字体，绘制方式与普通 Surface 完全一致；
// 画完用 DrawLayer 贴回父面（只做一次内存拷贝，不进脏矩形上传通道）。
func (s *Surface) Layer(key string, w, h int) *Surface {
	s.ensure()
	if s.layers == nil {
		s.layers = map[string]*Surface{}
	}
	if sub, ok := s.layers[key]; ok && sub.w == w && sub.h == h && sub.scale == s.scale {
		return sub
	}
	sub := NewSurface(s.key+"/"+key, SurfaceOptions{W: w, H: h, Scale: s.scale, BG: s.bg, Persist: false})
	sub.font = s.font
	sub.fontSize = s.fontSize
	sub.fontWeight = s.fontWeight
	sub.ensure()
	s.layers[key] = sub
	return sub
}

// DropLayer 丢弃一块离屏图层（换主题 / 尺寸大步变化时释放内存）。
func (s *Surface) DropLayer(key string) {
	if s.layers == nil {
		return
	}
	delete(s.layers, key)
}

// DrawLayer 把离屏子面贴到当前面（dst 为逻辑像素矩形，跟随当前变换）。
func (s *Surface) DrawLayer(sub *Surface, dst RectF, opt SurfaceImageOpt) {
	if sub == nil || sub.buf == nil || dst.Empty() {
		return
	}
	s.ensure()
	op := 1 - opt.Opacity
	if op <= 0 {
		return
	}
	if op > 1 {
		op = 1
	}
	img := &image.NRGBA{
		Pix:    sub.buf.pix,
		Stride: sub.buf.w * 4,
		Rect:   image.Rect(0, 0, sub.buf.w, sub.buf.h),
	}
	if s.imageX(img, dst, opt, op) {
		return
	}
	srcRect := surfaceClip{}
	if !opt.Src.Empty() {
		srcRect = surfaceClip{opt.Src.X, opt.Src.Y, opt.Src.X + opt.Src.W, opt.Src.Y + opt.Src.H}
	}
	s.buf.drawImage(img, surfaceClip{s.dx(dst.X), s.dy(dst.Y), s.dx(dst.X + dst.W), s.dy(dst.Y + dst.H)}, srcRect, op, opt.Smooth)
}

// SurfaceInset 九宫格的四边不拉伸区域（逻辑像素）。
type SurfaceInset struct{ L, T, R, B float32 }

// Inset 构造九宫格边界（简写）。
func Inset(l, t, r, b float32) SurfaceInset { return SurfaceInset{L: l, T: t, R: r, B: b} }

// NinePatch 九宫格拉伸：四角不缩放，四边单向拉伸，中间双向拉伸。
// dst 小于四边之和时按比例压缩（不会画出负尺寸）。
func (s *Surface) NinePatch(src image.Image, dst RectF, ins SurfaceInset, opt SurfaceImageOpt) {
	if src == nil || dst.Empty() {
		return
	}
	bd := src.Bounds()
	sw, sh := float32(bd.Dx()), float32(bd.Dy())
	if sw <= 0 || sh <= 0 {
		return
	}
	il, it, ir, ib := ins.L, ins.T, ins.R, ins.B
	if il < 0 {
		il = 0
	}
	if it < 0 {
		it = 0
	}
	if ir < 0 {
		ir = 0
	}
	if ib < 0 {
		ib = 0
	}
	if il+ir > sw {
		k := sw / (il + ir)
		il *= k
		ir *= k
	}
	if it+ib > sh {
		k := sh / (it + ib)
		it *= k
		ib *= k
	}
	dl, dt, dr, db := il, it, ir, ib
	if dl+dr > dst.W {
		k := dst.W / (dl + dr)
		dl *= k
		dr *= k
	}
	if dt+db > dst.H {
		k := dst.H / (dt + db)
		dt *= k
		db *= k
	}
	// 源与目标的分割点（源按图像像素坐标，含 bounds 偏移；目标为逻辑像素）。
	sx := [4]float32{0, il, sw - ir, sw}
	sy := [4]float32{0, it, sh - ib, sh}
	ddx := [4]float32{0, dl, dst.W - dr, dst.W}
	ddy := [4]float32{0, dt, dst.H - db, dst.H}
	ox, oy := float32(bd.Min.X), float32(bd.Min.Y)
	for row := 0; row < 3; row++ {
		shgt := sy[row+1] - sy[row]
		dhgt := ddy[row+1] - ddy[row]
		if shgt <= 0 || dhgt <= 0 {
			continue
		}
		for col := 0; col < 3; col++ {
			swid := sx[col+1] - sx[col]
			dwid := ddx[col+1] - ddx[col]
			if swid <= 0 || dwid <= 0 {
				continue
			}
			o := opt
			o.Src = Rect(ox+sx[col], oy+sy[row], swid, shgt)
			s.Image(src, Rect(dst.X+ddx[col], dst.Y+ddy[row], dwid, dhgt), o)
		}
	}
}
