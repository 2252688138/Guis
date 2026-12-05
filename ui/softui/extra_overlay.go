// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 浮层 / 占位类 CPU 组件补全：气泡提示 / 弹窗 / 抽屉 / 空状态 / 骨架屏 / 环形进度。
//
// 浮层必须最后绘制：命中区按登记顺序倒查，最后登记的即最上层，因此弹窗 / 抽屉
// 画在页面内容之后，底层控件自然收不到这次点击。

import (
	"math"

	"github.com/2252688138/Guis/ui"
)

// Tooltip 气泡提示：画在 anchor 上方（上方空间不够时改到下方）。on=false 时不画。
func (c *Ctx) Tooltip(id string, anchor ui.RectF, text string, on bool) {
	if !on || text == "" {
		return
	}
	p := c.Pal
	tw, _ := c.Measure(text, fsSmall, wtRegular)
	bw := tw + 20
	bh := float32(26)
	bx := anchor.X + anchor.W/2 - bw/2
	by := anchor.Y - bh - 8
	if by < 4 {
		by = anchor.Y + anchor.H + 8
	}
	box := ui.Rect(bx, by, bw, bh)
	c.S.Shadow(box, 7, 12, 0, 4, p.Shadow)
	c.S.FillRoundRect(box, 7, mix(p.Panel, p.Ink, 0.10))
	c.TextMid(box, text, fsSmall, wtRegular, "#ffffff")
	// 小三角
	cx := anchor.X + anchor.W/2
	tri := []ui.SurfacePoint{
		{X: cx - 5, Y: by + bh},
		{X: cx + 5, Y: by + bh},
		{X: cx, Y: by + bh + 5},
	}
	if by > anchor.Y {
		tri = []ui.SurfacePoint{
			{X: cx - 5, Y: by},
			{X: cx + 5, Y: by},
			{X: cx, Y: by - 5},
		}
	}
	c.S.FillPolygon(tri, mix(p.Panel, p.Ink, 0.10))
}

// Modal 居中对话框：遮罩 + 面板 + 标题 / 正文 + 取消 / 确定。返回 (确定, 取消)。
func (c *Ctx) Modal(id string, area ui.RectF, title, text, okLabel, cancelLabel string) (bool, bool) {
	p := c.Pal
	// 遮罩：登记命中区，吃掉底层控件的点击。
	if c.area(id+"·mask", area) {
		c.S.FillRect(area, rgba("#000000", 0.08))
	}
	c.S.FillRect(area, rgba("#000000", 0.42))
	if okLabel == "" {
		okLabel = "确定"
	}
	if cancelLabel == "" {
		cancelLabel = "取消"
	}
	w := clampF(area.W*0.42, 300, 420)
	h := float32(184)
	box := ui.Rect(area.X+(area.W-w)/2, area.Y+(area.H-h)/2, w, h)
	c.S.Shadow(box, 14, 28, 0, 12, p.Shadow)
	c.S.FillRoundRect(box, 14, p.Panel)
	c.S.StrokeRoundRect(box, 14, 1, p.Border)
	pad := float32(20)
	c.TextIn(ui.Rect(box.X+pad, box.Y+16, box.W-2*pad, 22), title, fsTitle+1, wtSemi, p.Ink, ui.SurfaceAlignLeft)
	c.TextWrap(ui.Rect(box.X+pad, box.Y+46, box.W-2*pad, h-130), text, fsBody, wtRegular, 19, p.InkSub)
	// 关闭叉
	xr := ui.Rect(box.X+box.W-36, box.Y+14, 20, 20)
	if c.area(id+"·x", xr) {
		c.S.FillCircle(xr.X+10, xr.Y+10, 10, mix(p.Panel, p.Ink, 0.10))
	}
	c.TextMid(xr, "✕", fsSmall, wtSemi, p.Muted)

	bw, bh := float32(84), float32(34)
	br2 := ui.Rect(box.X+box.W-pad-bw, box.Y+h-pad-bh, bw, bh)
	br1 := ui.Rect(br2.X-bw-10, br2.Y, bw, bh)
	ok, cancel := false, c.hit(id+"·x")
	drawBtn := func(r ui.RectF, bid, label string, primary bool) bool {
		hov := c.area(bid, r)
		bg := p.Card
		col := p.InkSub
		if primary {
			bg = p.Accent
			col = "#ffffff"
			if hov {
				bg = mix(p.Accent, "#ffffff", 0.14)
			}
		} else if hov {
			bg = mix(p.Card, p.Ink, 0.08)
		}
		c.S.FillRoundRect(r, 8, bg)
		if !primary {
			c.S.StrokeRoundRect(r, 8, 1, p.Border)
		}
		c.TextMid(r, label, fsBody, wtMedium, col)
		return c.hit(bid)
	}
	if drawBtn(br1, id+"·cancel", cancelLabel, false) {
		cancel = true
	}
	if drawBtn(br2, id+"·ok", okLabel, true) {
		ok = true
	}
	return ok, cancel
}

// Drawer 右侧抽屉：左侧半透明遮罩 + 右侧面板，返回内容区与是否点了关闭。
func (c *Ctx) Drawer(id string, area ui.RectF, w float32, title, sub string) (ui.RectF, bool) {
	p := c.Pal
	w = clampF(w, 260, area.W*0.82)
	panel := ui.Rect(area.X+area.W-w, area.Y, w, area.H)
	if c.area(id+"·mask", ui.Rect(area.X, area.Y, area.W-w, area.H)) {
		c.S.FillRect(ui.Rect(area.X, area.Y, area.W-w, area.H), rgba("#000000", 0.06))
	}
	c.S.FillRect(ui.Rect(area.X, area.Y, area.W-w, area.H), rgba("#000000", 0.38))
	c.S.Shadow(panel, 0, 26, -8, 0, p.Shadow)
	c.S.FillRect(panel, p.Panel)
	c.S.FillRect(ui.Rect(panel.X, panel.Y, 1, panel.H), p.Border)

	pad := float32(20)
	c.TextIn(ui.Rect(panel.X+pad, panel.Y+18, panel.W-2*pad-28, 22), title, fsTitle+1, wtSemi, p.Ink, ui.SurfaceAlignLeft)
	if sub != "" {
		c.TextIn(ui.Rect(panel.X+pad, panel.Y+42, panel.W-2*pad-28, 18), sub, fsSmall, wtRegular, p.Muted, ui.SurfaceAlignLeft)
	}
	xr := ui.Rect(panel.X+panel.W-40, panel.Y+16, 22, 22)
	hov := c.area(id+"·x", xr)
	if hov {
		c.S.FillCircle(xr.X+11, xr.Y+11, 11, mix(p.Panel, p.Ink, 0.10))
	}
	c.TextMid(xr, "✕", fsBody, wtSemi, p.Muted)
	close := c.hit(id + "·x")
	inner := ui.Rect(panel.X+pad, panel.Y+72, panel.W-2*pad, panel.H-72-pad)
	return inner, close
}

// Empty 空状态：居中字形 + 标题 + 说明。
func (c *Ctx) Empty(r ui.RectF, glyph, title, sub string) {
	p := c.Pal
	if glyph == "" {
		glyph = "▤"
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	c.S.FillCircle(cx, cy-24, 28, mix(p.Card, p.Ink, 0.04))
	c.TextMid(ui.Rect(cx-28, cy-52, 56, 56), glyph, 24, wtRegular, p.Border)
	c.TextIn(ui.Rect(r.X, cy+12, r.W, 20), title, fsBody, wtSemi, p.InkSub, ui.SurfaceAlignCenter)
	if sub != "" {
		c.TextIn(ui.Rect(r.X, cy+34, r.W, 18), sub, fsSmall, wtRegular, p.Muted, ui.SurfaceAlignCenter)
	}
}

// SkeletonBlock 骨架屏（标题条 + 若干正文行，呼吸闪烁）。
func (c *Ctx) SkeletonBlock(r ui.RectF) {
	p := c.Pal
	ph := float32(0.5 + 0.5*math.Sin(float64(c.T*2.6)))
	bar := func(rr ui.RectF, rad float32) {
		c.S.FillRoundRect(rr, rad, mix(p.Card, p.Ink, 0.06+0.06*ph))
	}
	bar(ui.Rect(r.X, r.Y, r.W*0.42, 14), 7)
	y := r.Y + 26
	for i := 0; i < 3; i++ {
		if y+10 > r.Y+r.H {
			break
		}
		w := r.W
		if i == 2 {
			w = r.W * 0.62
		}
		bar(ui.Rect(r.X, y, w, 10), 5)
		y += 18
	}
}

// ProgressRing 环形进度（0~1），带底色轨道。
func (c *Ctx) ProgressRing(cx, cy, rad, width, v float32, color string) {
	p := c.Pal
	if color == "" {
		color = p.Accent
	}
	v = clamp01(v)
	c.S.StrokeCircle(cx, cy, rad, width, mix(p.Card, p.Ink, 0.08))
	c.S.Arc(cx, cy, rad, width, -90, -90+360*v, color)
}
