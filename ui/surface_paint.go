// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 绘制：每帧 CPU 光栅 → 脏矩形增量上传纹理 → DrawImage 合成。
// 与 canvas_paint.go 的区别：Canvas 每次（形状变化时）整幅上传，Surface 只上传
// 本帧真正改动过的矩形，局部动画（小区域闪烁 / 波形）几乎不产生上传流量。

import (
	"github.com/2252688138/Guis/internal/geom"
	"github.com/2252688138/Guis/internal/gpu"
)

// paintSurface 绘制 Surface 节点。
func (a *App) paintSurface(n *Node, r geom.Rect) {
	s := n.Surface
	if a == nil || s == nil {
		return
	}
	// 默认字体来自 App 的字体缓存（业务没显式给 Font 时用）。
	if s.font == nil && a.fonts != nil {
		s.font = a.fonts.get(s.fontSize, s.fontWeight)
	}
	// 交互与坐标换算：记录本帧绘制区域（去掉内边距），把面内回调桥接到节点事件。
	s.setView(
		r.W-n.Style.Pad.Left-n.Style.Pad.Right,
		r.H-n.Style.Pad.Top-n.Style.Pad.Bottom,
		n.Style.Pad.Left, n.Style.Pad.Top,
	)
	s.syncInput(n)
	// 没有脏区、也不是逐帧动画时，直接跳过整帧回调：
	// 省掉每帧的 begin/endFrame 与业务侧 onFrame，静止时 CPU 接近 0。
	if s.needFrame() {
		s.frame()
	}
	// 开启逐帧重绘时点亮高速帧泵（paint 头部已过，这里补一次）。
	if s.animate {
		a.animating, a.animFast = true, true
	}
	if a.r == nil || s.buf == nil {
		return // 离屏 / 测试：只做 CPU 光栅，不上传
	}
	bw, bh := s.buf.w, s.buf.h
	if s.tex == nil || s.tw != bw || s.th != bh {
		if s.tex != nil {
			a.r.DeleteTexture(s.tex)
		}
		s.tex = a.r.NewTextureRGBA(bw, bh, s.buf.pix)
		s.tw, s.th = bw, bh
		s.stats.Uploads++
		s.stats.UploadBytes += len(s.buf.pix)
		s.stats.LastUpload = RectF{X: 0, Y: 0, W: float32(bw), H: float32(bh)}
	} else if x0, y0, x1, y1, ok := s.buf.dirtyArea(); ok {
		sub := s.buf.subImage(x0, y0, x1, y1)
		a.r.UpdateTextureRGBA(s.tex, x0, y0, x1-x0, y1-y0, sub)
		s.stats.Uploads++
		s.stats.UploadBytes += len(sub)
		s.stats.LastUpload = RectF{X: float32(x0), Y: float32(y0), W: float32(x1 - x0), H: float32(y1 - y0)}
	}
	if s.tex == nil {
		return
	}
	a.r.DrawImage(gpu.Image{
		Rect:   r,
		Tex:    s.tex,
		Tint:   gpu.Paint{R: 1, G: 1, B: 1, A: 1},
		Radius: n.Style.Radius,
	})
}
