// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 基础控件：按钮 / 图标按钮 / 开关 / 复选 / 单选 / 滑块 / 分段 / 进度 / 加载 /
// 徽章 / 标签 / 头像 / 分隔线 / 卡片 / 滚动条 / 轻提示。
//
// 全部是纯 CPU 光栅（ui.Surface），不产生顶点、不依赖着色器：
// 每个控件在自己的矩形里绘制并登记命中区，返回值表示本帧的交互结果。

import "github.com/2252688138/Guis/ui"

// ButtonKind 按钮样式。
type ButtonKind int

const (
	// Primary 主按钮（强调色实底）。
	Primary ButtonKind = iota
	// Secondary 次按钮（卡片底 + 边框）。
	Secondary
	// Ghost 幽灵按钮（无底色，hover 才出淡底）。
	Ghost
	// Danger 危险按钮（危险色实底）。
	Danger
)

// 常用字号 / 字重。
const (
	fsTitle   float32 = 15
	fsBody    float32 = 13
	fsSmall   float32 = 11.5
	wtRegular int32   = 400
	wtMedium  int32   = 500
	wtSemi    int32   = 600
)

// Button 按钮，返回本帧是否被点击。
func (c *Ctx) Button(id string, r ui.RectF, label string, kind ButtonKind) bool {
	hov := c.area(id, r)
	c.a11y(id, ui.A11yButton, label, "")
	clicked := c.hit(id)
	down := c.pressed(id)
	p := c.Pal
	fill, ink, border := p.Card, p.Ink, p.Border
	switch kind {
	case Primary:
		fill, ink, border = p.Accent, "#ffffff", ""
	case Danger:
		fill, ink, border = p.Danger, "#ffffff", ""
	case Ghost:
		fill, ink, border = "", p.InkSub, ""
	}
	if hov {
		switch {
		case kind == Ghost:
			fill = p.Fade(p.Ink, 0.08)
		default:
			fill = mix(fill, p.Ink, 0.10)
		}
		ink = p.Ink
	}
	if down {
		fill = mix(ink, p.BG, 0.35)
	}
	rad := clampF(r.H*0.28, 4, 10)
	if fill != "" {
		c.S.FillRoundRect(r, rad, fill)
	}
	if border != "" {
		c.S.StrokeRoundRect(r, rad, 1, border)
	}
	c.TextMid(r, label, fsBody, wtMedium, ink)
	return clicked
}

// IconButton 方形图标按钮（图标用字符，例如 "+" "×" "⚙"）。
func (c *Ctx) IconButton(id string, r ui.RectF, glyph string, active bool) bool {
	hov := c.area(id, r)
	c.a11y(id, ui.A11yButton, glyph, "")
	clicked := c.hit(id)
	p := c.Pal
	rad := clampF(r.H*0.28, 4, 10)
	switch {
	case active:
		c.S.FillRoundRect(r, rad, p.Selection)
	case hov:
		c.S.FillRoundRect(r, rad, p.Fade(p.Ink, 0.08))
	}
	ink := p.InkSub
	if hov || active {
		ink = p.Ink
	}
	c.TextMid(r, glyph, fsTitle, wtRegular, ink)
	return clicked
}

// Switch 开关，返回本帧是否被切换。w/h 固定 44×24，x/y 为左上角。
func (c *Ctx) Switch(id string, x, y float32, on *bool) bool {
	const w, h float32 = 44, 24
	r := ui.Rect(x, y, w, h)
	hov := c.area(id, r)
	c.a11y(id, ui.A11ySwitch, "", "off")
	changed := false
	if c.hit(id) && on != nil {
		*on = !*on
		changed = true
	}
	if on != nil && *on {
		c.a11y(id, ui.A11ySwitch, "", "on")
	}
	p := c.Pal
	track := p.Border
	if on != nil && *on {
		track = p.Accent
	}
	if hov {
		track = mix(track, p.Ink, 0.12)
	}
	c.S.FillRoundRect(r, h/2, track)
	kx := x + h/2
	if on != nil && *on {
		kx = x + w - h/2
	}
	c.S.FillCircle(kx, y+h/2, h/2-3, "#ffffff")
	return changed
}

// SwitchRow 带标题 / 副标题的开关行（自助设置面板常用），返回本帧是否被切换。
func (c *Ctx) SwitchRow(id, title, sub string, r ui.RectF, on *bool) bool {
	hov := c.area(id, r)
	c.a11y(id, ui.A11ySwitch, title, "off")
	if on != nil && *on {
		c.a11y(id, ui.A11ySwitch, title, "on")
	}
	changed := false
	if c.hit(id) && on != nil {
		*on = !*on
		changed = true
	}
	p := c.Pal
	if hov {
		c.S.FillRoundRect(r, 8, p.Fade(p.Ink, 0.05))
	}
	tx := r.X + 12
	if sub == "" {
		c.TextIn(ui.Rect(tx, r.Y, r.W-72, r.H), title, fsBody, wtMedium, p.Ink, ui.SurfaceAlignLeft)
	} else {
		c.TextIn(ui.Rect(tx, r.Y+6, r.W-72, r.H/2-4), title, fsBody, wtMedium, p.Ink, ui.SurfaceAlignLeft)
		c.TextIn(ui.Rect(tx, r.Y+r.H/2-2, r.W-72, r.H/2-4), sub, fsSmall, wtRegular, p.Muted, ui.SurfaceAlignLeft)
	}
	// 开关本体复用 Switch 的绘制与命中（用派生 ID，避免命中区被父行覆盖）。
	c.switchAt(id+"/sw", r.X+r.W-12-44, r.Y+(r.H-24)/2, on)
	if changed {
		return true
	}
	return false
}

// switchAt 只画不返回的开关（内部用：命中祖先 ID）。
func (c *Ctx) switchAt(id string, x, y float32, on *bool) bool {
	const w, h float32 = 44, 24
	r := ui.Rect(x, y, w, h)
	hov := c.area(id, r)
	c.a11y(id, ui.A11ySwitch, "", "off")
	changed := false
	if c.hit(id) && on != nil {
		*on = !*on
		changed = true
	}
	if on != nil && *on {
		c.a11y(id, ui.A11ySwitch, "", "on")
	}
	p := c.Pal
	track := p.Border
	if on != nil && *on {
		track = p.Accent
	}
	if hov {
		track = mix(track, p.Ink, 0.12)
	}
	c.S.FillRoundRect(r, h/2, track)
	kx := x + h/2
	if on != nil && *on {
		kx = x + w - h/2
	}
	c.S.FillCircle(kx, y+h/2, h/2-3, "#ffffff")
	return changed
}

// Checkbox 复选框，返回本帧是否被切换。
func (c *Ctx) Checkbox(id, label string, x, y float32, on *bool) bool {
	box := float32(18)
	r := ui.Rect(x, y, box+8+float32(len([]rune(label)))*8, box)
	hov := c.area(id, r)
	c.a11y(id, ui.A11yCheckBox, label, "")
	changed := false
	if c.hit(id) && on != nil {
		*on = !*on
		changed = true
	}
	p := c.Pal
	b := ui.Rect(x, y, box, box)
	if on != nil && *on {
		c.S.FillRoundRect(b, 5, p.Accent)
		c.S.Polyline([]ui.SurfacePoint{
			{X: x + 4.5, Y: y + 9.5},
			{X: x + 7.8, Y: y + 13},
			{X: x + 13.6, Y: y + 6.2},
		}, 2, "#ffffff")
	} else {
		c.S.FillRoundRect(b, 5, p.Card)
		c.S.StrokeRoundRect(b, 5, 1, mix(p.Border, p.Ink, 0.12))
	}
	if hov {
		c.S.StrokeRoundRect(b, 5, 1, p.Accent)
	}
	if label != "" {
		c.TextIn(ui.Rect(x+box+8, y, 400, box), label, fsBody, wtRegular, p.Ink, ui.SurfaceAlignLeft)
	}
	return changed
}

// Radio 单选项，选中时把 sel 指向 idx，返回本帧是否被选中。
func (c *Ctx) Radio(id, label string, x, y float32, sel *int, idx int) bool {
	d := float32(18)
	r := ui.Rect(x, y, d+8+float32(len([]rune(label)))*8, d)
	hov := c.area(id, r)
	changed := false
	if c.hit(id) && sel != nil && *sel != idx {
		*sel = idx
		changed = true
	}
	p := c.Pal
	cx, cy := x+d/2, y+d/2
	on := sel != nil && *sel == idx
	if on {
		c.S.StrokeCircle(cx, cy, d/2-1, 2, p.Accent)
		c.S.FillCircle(cx, cy, d/2-5, p.Accent)
	} else {
		c.S.StrokeCircle(cx, cy, d/2-1, 1.5, mix(p.Border, p.Ink, 0.12))
	}
	if hov && !on {
		c.S.StrokeCircle(cx, cy, d/2-1, 1.5, p.Accent)
	}
	if label != "" {
		c.TextIn(ui.Rect(x+d+8, y, 400, d), label, fsBody, wtRegular, p.Ink, ui.SurfaceAlignLeft)
	}
	return changed
}

// Slider 单值滑块（lo..hi），拖动即写回 v，返回本帧值是否变化。
func (c *Ctx) Slider(id string, r ui.RectF, v *float32, lo, hi float32) bool {
	if v == nil {
		return false
	}
	hov := c.area(id, r)
	p := c.Pal
	pad := float32(9)
	c.a11y(id, ui.A11ySlider, "", "")
	cy := r.Y + r.H/2
	track := ui.Rect(r.X+pad, cy-2.5, r.W-2*pad, 5)
	if track.W < 6 {
		return false
	}
	span := hi - lo
	changed := false
	if c.pressed(id) && span != 0 {
		t := clamp01((c.mx - track.X) / track.W)
		nv := lo + t*span
		if nv < lo {
			nv = lo
		}
		if nv > hi {
			nv = hi
		}
		if nv != *v {
			*v = nv
			changed = true
		}
	}
	t := float32(0)
	if span != 0 {
		t = clamp01((*v - lo) / span)
	}
	c.S.FillRoundRect(track, 2.5, p.Border)
	if t > 0 {
		c.S.FillRoundRect(ui.Rect(track.X, track.Y, track.W*t, track.H), 2.5, p.Accent)
	}
	kx := track.X + track.W*t
	kr := float32(7.5)
	if hov || c.pressed(id) {
		kr = 8.5
	}
	c.S.FillCircle(kx, cy, kr+1.5, rgba("#000000", 0.22))
	c.S.FillCircle(kx, cy, kr, "#ffffff")
	c.S.StrokeCircle(kx, cy, kr, 1.5, p.Accent)
	return changed
}

// Segmented 分段选择器，返回本帧选项是否变化。
func (c *Ctx) Segmented(id string, r ui.RectF, items []string, cur *int) bool {
	c.area(id, r)
	p := c.Pal
	rad := clampF(r.H*0.3, 5, 9)
	c.S.FillRoundRect(r, rad, p.Card)
	c.S.StrokeRoundRect(r, rad, 1, p.Border)
	n := len(items)
	if n == 0 {
		return false
	}
	segW := r.W / float32(n)
	changed := false
	for i, it := range items {
		sr := ui.Rect(r.X+segW*float32(i), r.Y, segW, r.H)
		c.area(id+"/"+itoa(i), sr)
		on := cur != nil && *cur == i
		if on {
			ir := ui.Rect(sr.X+3, sr.Y+3, sr.W-6, sr.H-6)
			c.S.FillRoundRect(ir, clampF(rad-2, 3, 8), p.Accent)
		}
		ink := p.InkSub
		if on {
			ink = "#ffffff"
		}
		c.TextMid(sr, it, fsSmall+1, wtMedium, ink)
		if c.hit(id+"/"+itoa(i)) && cur != nil && *cur != i {
			*cur = i
			changed = true
		}
	}
	return changed
}

// Progress 进度条（v 取 0..1）；striped 为真时叠加流动斜纹。
func (c *Ctx) Progress(r ui.RectF, v float32, color string, striped bool) {
	p := c.Pal
	rad := r.H / 2
	v = clamp01(v)
	c.S.FillRoundRect(r, rad, p.Border)
	if v <= 0 {
		return
	}
	if color == "" {
		color = p.Accent
	}
	fill := ui.Rect(r.X, r.Y, r.W*v, r.H)
	c.S.FillRoundRect(fill, rad, color)
	if striped && fill.W > 6 {
		c.S.ClipRound(fill, rad, func() {
			off := c.T * 26
			for x := -r.H; x < fill.W+r.H; x += 12 {
				sx := r.X + x + float32(int(off)%12)
				c.S.Line(sx, r.Y+r.H, sx+r.H, r.Y, 2, rgba("#ffffff", 0.18))
			}
		})
	}
}

// Spinner 旋转加载圈（时间驱动，需要每帧重绘）。
func (c *Ctx) Spinner(r ui.RectF, color string) {
	p := c.Pal
	if color == "" {
		color = p.Accent
	}
	rad := minf(r.W, r.H) / 2
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	base := c.T*330 - 90
	c.S.StrokeCircle(cx, cy, rad, 2, p.Fade(color, 0.18))
	c.S.Arc(cx, cy, rad, 2, base, base+110, color)
}

// Badge 徽章（小胶囊），返回占宽。
func (c *Ctx) Badge(x, y float32, text, color string) float32 {
	p := c.Pal
	if color == "" {
		color = p.Accent
	}
	tw, th := c.Measure(text, fsSmall, wtMedium)
	w := tw + 16
	h := th + 6
	if h < 18 {
		h = 18
	}
	r := ui.Rect(x, y, w, h)
	c.S.FillRoundRect(r, h/2, rgba(color, 0.18))
	c.S.StrokeRoundRect(r, h/2, 1, rgba(color, 0.45))
	c.TextMid(r, text, fsSmall, wtMedium, color)
	return w
}

// Tag 胶囊标签；close 为真时右侧带 ×（返回关闭点击）。
func (c *Ctx) Tag(id, label string, x, y float32, close bool) (w float32, clicked, closed bool) {
	p := c.Pal
	tw, th := c.Measure(label, fsSmall, wtRegular)
	h := th + 10
	if h < 22 {
		h = 22
	}
	w = tw + 24
	if close {
		w += 18
	}
	r := ui.Rect(x, y, w, h)
	hov := c.area(id, r)
	clicked = c.hit(id)
	if close {
		closed = c.hit(id + "/x")
	}
	bg := p.Card
	if hov {
		bg = mix(p.Card, p.Ink, 0.08)
	}
	c.S.FillRoundRect(r, h/2, bg)
	c.S.StrokeRoundRect(r, h/2, 1, p.Border)
	c.TextIn(ui.Rect(x+10, y, tw+14, h), label, fsSmall, wtRegular, p.InkSub, ui.SurfaceAlignLeft)
	if close {
		xr := ui.Rect(x+w-h, y+2, h-4, h-4)
		c.area(id+"/x", xr)
		c.TextMid(xr, "×", fsBody, wtRegular, p.Muted)
	}
	return w, clicked, closed
}

// Avatar 圆形头像（颜色底 + 首字母）。
func (c *Ctx) Avatar(cx, cy, rad float32, initial, color string) {
	p := c.Pal
	if color == "" {
		color = p.Accent
	}
	c.S.FillCircle(cx, cy, rad, color)
	ir := ui.Rect(cx-rad, cy-rad, rad*2, rad*2)
	c.TextMid(ir, initial, rad*0.85, wtSemi, "#ffffff")
}

// Divider 1px 分隔线。
func (c *Ctx) Divider(r ui.RectF) { c.S.FillRect(ui.Rect(r.X, r.Y+r.H/2, r.W, 1), c.Pal.Border) }

// Card 圆角卡片（带标题 / 副标题），返回内容区（标题下方）。
func (c *Ctx) Card(r ui.RectF, title, sub string) ui.RectF {
	p := c.Pal
	rad := float32(12)
	c.S.Shadow(r, rad, 14, 0, 4, p.Shadow)
	c.S.FillRoundRect(r, rad, p.Card)
	c.S.StrokeRoundRect(r, rad, 1, p.Border)
	pad := float32(14)
	top := r.Y + pad
	if title != "" {
		c.TextIn(ui.Rect(r.X+pad, top, r.W-2*pad, 20), title, fsTitle, wtSemi, p.Ink, ui.SurfaceAlignLeft)
		top += 24
	}
	if sub != "" {
		c.TextIn(ui.Rect(r.X+pad, top, r.W-2*pad, 18), sub, fsSmall, wtRegular, p.Muted, ui.SurfaceAlignLeft)
		top += 22
	}
	return ui.Rect(r.X+pad, top, r.W-2*pad, r.Y+r.H-pad-top)
}

// Scrollbar 竖向滚动条；off/total/view 为偏移、内容总高、视口高，
// 返回本帧拖动后的偏移（不拖动时原值返回）。
func (c *Ctx) Scrollbar(id string, track ui.RectF, off, total, view float32) float32 {
	p := c.Pal
	if total <= view || view <= 0 || track.H <= 0 {
		return off
	}
	if off > total-view {
		off = total - view
	}
	if off < 0 {
		off = 0
	}
	hov := c.area(id, track)
	thumbH := track.H * view / total
	if thumbH < 24 {
		thumbH = 24
	}
	maxOff := total - view
	thumbY := track.Y + (track.H-thumbH)*(off/maxOff)
	if c.pressed(id) {
		y := clampF(c.my-thumbH/2, track.Y, track.Y+track.H-thumbH)
		off = (y - track.Y) / (track.H - thumbH) * maxOff
	}
	col := p.Fade(p.Ink, 0.14)
	if hov || c.pressed(id) {
		col = p.Fade(p.Ink, 0.30)
	}
	thumb := ui.Rect(track.X, thumbY, track.W, thumbH)
	c.S.FillRoundRect(thumb, track.W/2, col)
	return off
}

// Toast 轻提示（右下角浮层条）。
func (c *Ctx) Toast(r ui.RectF, text string) {
	p := c.Pal
	rad := float32(10)
	c.S.Shadow(r, rad, 16, 0, 6, p.Shadow)
	c.S.FillRoundRect(r, rad, mix(p.Panel, p.Ink, 0.10))
	c.S.StrokeRoundRect(r, rad, 1, p.Border)
	c.S.FillRoundRect(ui.Rect(r.X, r.Y+8, 3, r.H-16), 1.5, p.Accent)
	c.TextIn(ui.Rect(r.X+14, r.Y, r.W-24, r.H), text, fsBody, wtRegular, p.Ink, ui.SurfaceAlignLeft)
}

// itoa 小整数转字符串（避免为几个下标引入 strconv）。
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [12]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// minf 两个 float32 取小。
func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
