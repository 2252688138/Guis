// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 表单类 CPU 组件补全：带标签输入 / 多行输入 / 搜索框 / 下拉选择 / 数值步进 /
// 颜色色板 / 评分 / 上传区 / 键帽。
//
// 与 basic.go、input.go 里的组件一致：立即模式，每帧按绘制顺序调用，命中区由
// area/hit 登记，状态全部放在调用方传入的指针里（展开态等瞬时 UI 状态放包级 map）。

import (
	"strconv"
	"strings"

	"github.com/2252688138/Guis/ui"
)

// popOpen 下拉 / 弹层类组件的展开态（立即模式没有组件实例，只能挂在 id 上）。
var popOpen = map[string]bool{}

// PopOpen 查询某个下拉框 / 弹层当前是否展开（供调用方判断是否需要吃掉滚轮）。
func PopOpen(id string) bool { return popOpen[id] }

// ClosePop 收起指定弹层。
func ClosePop(id string) { delete(popOpen, id) }

// fieldLabelH 标签行高（标签在输入框上方）。
const fieldLabelH float32 = 17

// TextBox 带标签的单行输入框：标签在上，输入框在下。返回「值被修改或回车提交」。
func (c *Ctx) TextBox(id string, r ui.RectF, label string, text *string, ph string) bool {
	if label != "" {
		c.TextIn(ui.Rect(r.X, r.Y, r.W, fieldLabelH), label, fsSmall, wtMedium, c.Pal.InkSub, ui.SurfaceAlignLeft)
	}
	ir := ui.Rect(r.X, r.Y+fieldLabelH, r.W, r.H-fieldLabelH)
	if ir.H <= 0 {
		return false
	}
	return c.Input(id, ir, text, ph)
}

// TextArea 多行输入框：回车换行，超出高度后按光标位置自动滚动。
// 返回「值被修改」。
func (c *Ctx) TextArea(id string, r ui.RectF, text *string, ph string) bool {
	if text == nil {
		return false
	}
	p := c.Pal
	hov := c.area(id, r)
	focused := c.focus == id
	st := c.edit(id)
	changed := false

	if !st.synced {
		st.text = *text
		st.caret = runeLen(st.text)
		st.sel = st.caret
		st.synced = true
	} else if !focused && st.text != *text {
		st.text = *text
		st.caret = runeLen(st.text)
		st.sel = st.caret
	}

	if focused && !c.keysOn {
		c.keysOn = true
		rs := []rune(st.text)
		for _, ev := range c.keys {
			switch {
			case ev.Rune > 0:
				a, b := runeSel(st.caret, st.sel)
				rs = append(rs[:a], append([]rune{ev.Rune}, rs[b:]...)...)
				st.caret, st.sel = a+1, a+1
			case ev.Key == "enter":
				a, b := runeSel(st.caret, st.sel)
				rs = append(rs[:a], append([]rune{'\n'}, rs[b:]...)...)
				st.caret, st.sel = a+1, a+1
			case ev.Key == "backspace":
				a, b := runeSel(st.caret, st.sel)
				if a == b && a > 0 {
					a--
				}
				if b > a {
					rs = append(rs[:a], rs[b:]...)
				}
				st.caret, st.sel = a, a
			case ev.Key == "delete":
				a, b := runeSel(st.caret, st.sel)
				if a == b && b < len(rs) {
					b++
				}
				if b > a {
					rs = append(rs[:a], rs[b:]...)
				}
				st.caret, st.sel = a, a
			case ev.Key == "left":
				if st.caret > 0 {
					st.caret--
				}
				st.sel = st.caret
			case ev.Key == "right":
				if st.caret < len(rs) {
					st.caret++
				}
				st.sel = st.caret
			case ev.Key == "esc":
				c.focus = ""
				focused = false
			}
		}
		st.text = string(rs)
		if st.text != *text {
			*text = st.text
			changed = true
		}
	}

	// ---- 绘制 ----
	rad := clampF(r.H*0.12, 5, 10)
	bg := p.Card
	if hov {
		bg = mix(p.Card, p.Ink, 0.05)
	}
	c.S.FillRoundRect(r, rad, bg)
	border := p.Border
	if focused {
		border = p.Accent
	}
	c.S.StrokeRoundRect(r, rad, 1.5, border)

	pad := float32(10)
	inner := ui.Rect(r.X+pad, r.Y+pad, r.W-2*pad, r.H-2*pad)
	if inner.W <= 4 || inner.H <= 4 {
		return changed
	}
	f := c.font(fsBody, wtRegular)
	lineH := float32(19)
	rs := []rune(st.text)
	if st.caret > len(rs) {
		st.caret = len(rs)
	}
	if st.caret < 0 {
		st.caret = 0
	}

	// 光标所在行 → 自动滚动，保证光标行可见。
	line := 0
	colX := float32(0)
	{
		start := 0
		for i := 0; i < st.caret; i++ {
			if rs[i] == '\n' {
				line++
				start = i + 1
			}
		}
		colX, _ = c.Measure(string(rs[start:st.caret]), fsBody, wtRegular)
	}
	maxScroll := float32(line)*lineH + lineH - inner.H
	if maxScroll < 0 {
		maxScroll = 0
	}
	if float32(line)*lineH-st.scroll > inner.H-lineH {
		st.scroll = float32(line)*lineH - (inner.H - lineH)
	}
	if st.scroll > maxScroll {
		st.scroll = maxScroll
	}
	if st.scroll < 0 {
		st.scroll = 0
	}

	c.S.Clip(inner, func() {
		if st.text == "" && ph != "" {
			c.S.Text(inner.X, inner.Y, ph, ui.SurfaceTextStyle{Font: f, Color: p.Muted, MaxW: inner.W, Ellipsis: true})
			return
		}
		y := inner.Y - st.scroll
		for _, ln := range strings.Split(st.text, "\n") {
			if y+lineH >= inner.Y-1 && y <= inner.Y+inner.H {
				c.S.Text(inner.X, y, ln, ui.SurfaceTextStyle{Font: f, Color: p.Ink, MaxW: inner.W, Ellipsis: true})
			}
			y += lineH
		}
	})

	if focused && int(c.T*2)%2 == 0 {
		cy := inner.Y - st.scroll + float32(line)*lineH
		c.S.FillRect(ui.Rect(inner.X+colX, cy+1, 1.5, lineH-3), p.Ink)
	}
	return changed
}

// Search 搜索框（左侧放大镜字形 + 右侧清空），返回是否发生修改。
func (c *Ctx) Search(id string, r ui.RectF, text *string, ph string) bool {
	p := c.Pal
	if ph == "" {
		ph = "搜索…"
	}
	inner := ui.Rect(r.X+28, r.Y, r.W-58, r.H)
	changed := c.Input(id, inner, text, ph)
	// 输入框自身不画边框，这里统一补一层容器样式。
	rad := clampF(r.H*0.28, 5, 10)
	c.S.FillRoundRect(ui.Rect(r.X-2, r.Y-2, r.W+4, r.H+4), rad+2, p.Card)
	c.S.StrokeRoundRect(ui.Rect(r.X-2, r.Y-2, r.W+4, r.H+4), rad+2, 1, p.Border)
	// 放大镜自绘（圆 + 斜柄），避免依赖字体里的 ⌕ 字形。
	mcx, mcy := r.X+15, r.Y+r.H/2-1
	c.S.StrokeCircle(mcx, mcy, 5, 1.6, p.Muted)
	c.S.Line(mcx+4, mcy+4, mcx+9, mcy+9, 1.6, p.Muted)
	if text != nil && *text != "" {
		clr := ui.Rect(r.X+r.W-26, r.Y+(r.H-16)/2, 16, 16)
		if c.area(id+"·clr", clr) {
			c.S.FillCircle(clr.X+8, clr.Y+8, 8, mix(p.Card, p.Ink, 0.12))
		}
		c.TextMid(clr, "✕", fsSmall, wtSemi, p.Muted)
		if c.hit(id + "·clr") {
			*text = ""
			changed = true
		}
	}
	return changed
}

// Dropdown 下拉选择：标签在上，选项列表展开时画在输入框下方（覆盖后续内容）。
// 返回「选中项发生变化」。
func (c *Ctx) Dropdown(id string, r ui.RectF, label string, items []string, cur *int) bool {
	if cur == nil || len(items) == 0 {
		return false
	}
	p := c.Pal
	if label != "" {
		c.TextIn(ui.Rect(r.X, r.Y, r.W, fieldLabelH), label, fsSmall, wtMedium, p.InkSub, ui.SurfaceAlignLeft)
	}
	fr := ui.Rect(r.X, r.Y+fieldLabelH, r.W, r.H-fieldLabelH)
	if fr.H <= 0 {
		return false
	}
	hov := c.area(id, fr)
	if c.hit(id) {
		popOpen[id] = !popOpen[id]
	}
	if *cur < 0 || *cur >= len(items) {
		*cur = 0
	}

	// ---- 字段框 ----
	rad := clampF(fr.H*0.28, 5, 10)
	bg := p.Card
	if hov || popOpen[id] {
		bg = mix(p.Card, p.Ink, 0.06)
	}
	c.S.FillRoundRect(fr, rad, bg)
	border := p.Border
	if popOpen[id] {
		border = p.Accent
	}
	c.S.StrokeRoundRect(fr, rad, 1.5, border)
	c.TextIn(ui.Rect(fr.X+11, fr.Y, fr.W-38, fr.H), items[*cur], fsBody, wtRegular, p.Ink, ui.SurfaceAlignLeft)
	c.TextMid(ui.Rect(fr.X+fr.W-24, fr.Y, 18, fr.H), map[bool]string{true: "▴", false: "▾"}[popOpen[id]], fsSmall, wtSemi, p.Muted)

	changed := false
	if !popOpen[id] {
		return false
	}

	// ---- 选项列表 ----
	rowH := float32(30)
	list := ui.Rect(fr.X, fr.Y+fr.H+4, fr.W, float32(len(items))*rowH+8)
	c.S.Shadow(list, 10, 16, 0, 6, p.Shadow)
	c.S.FillRoundRect(list, 10, p.Card)
	c.S.StrokeRoundRect(list, 10, 1, p.Border)
	clicked := false
	for i, it := range items {
		row := ui.Rect(list.X+4, list.Y+4+float32(i)*rowH, list.W-8, rowH)
		rh := c.area(id+"#"+strconv.Itoa(i), row)
		if rh {
			c.S.FillRoundRect(row, 7, mix(p.Card, p.Accent, 0.14))
		}
		if i == *cur {
			c.S.FillRoundRect(ui.Rect(row.X+6, row.Y+rowH/2-3, 6, 6), 3, p.Accent)
		}
		c.TextIn(ui.Rect(row.X+20, row.Y, row.W-26, row.H), it, fsBody, wtRegular, p.Ink, ui.SurfaceAlignLeft)
		if c.hit(id + "#" + strconv.Itoa(i)) {
			if i != *cur {
				*cur = i
				changed = true
			}
			clicked = true
		}
	}
	// 点到别处（本帧有点击但不在这张列表里）就收起。
	if clicked || (c.hasPl && !strings.HasPrefix(c.click, id)) {
		popOpen[id] = false
	}
	return changed
}

// Stepper 数值步进器：左减右加，中间显示当前值。返回「值发生变化」。
func (c *Ctx) Stepper(id string, r ui.RectF, v *float32, lo, hi, step float32, unit string) bool {
	if v == nil {
		return false
	}
	p := c.Pal
	changed := false
	btn := func(suffix, glyph string, delta float32) {
		br := ui.Rect(r.X+r.W-r.H, r.Y, r.H, r.H)
		if suffix == "-" {
			br = ui.Rect(r.X, r.Y, r.H, r.H)
		}
		hov := c.area(id+suffix, br)
		bg := p.Card
		if hov {
			bg = mix(p.Card, p.Ink, 0.08)
		}
		if c.pressed(id + suffix) {
			bg = mix(p.Card, p.Accent, 0.5)
		}
		c.S.FillRoundRect(br, clampF(br.H*0.28, 5, 9), bg)
		c.TextMid(br, glyph, fsTitle, wtSemi, p.InkSub)
		if c.hit(id + suffix) {
			nv := clampF(*v+delta, lo, hi)
			if nv != *v {
				*v = nv
				changed = true
			}
		}
	}
	mid := ui.Rect(r.X+r.H+6, r.Y, r.W-2*r.H-12, r.H)
	hov := c.area(id+"·mid", mid)
	bg := p.Card
	if hov {
		bg = mix(p.Card, p.Ink, 0.05)
	}
	c.S.FillRoundRect(mid, clampF(mid.H*0.28, 5, 9), bg)
	c.S.StrokeRoundRect(mid, clampF(mid.H*0.28, 5, 9), 1, p.Border)
	txt := strconv.FormatFloat(float64(*v), 'f', -1, 32)
	if unit != "" {
		txt += " " + unit
	}
	c.TextMid(mid, txt, fsBody, wtMedium, p.Ink)
	btn("-", "−", -step)
	btn("+", "+", step)
	return changed
}

// ColorSwatches 一排颜色色板，点击切换 cur。返回是否变化。
func (c *Ctx) ColorSwatches(id string, r ui.RectF, colors []string, cur *int) bool {
	if cur == nil || len(colors) == 0 {
		return false
	}
	changed := false
	n := float32(len(colors))
	gap := float32(10)
	sz := clampF((r.W-gap*(n-1))/n, 16, r.H)
	for i, col := range colors {
		cx := r.X + float32(i)*(sz+gap)
		cr := ui.Rect(cx, r.Y+(r.H-sz)/2, sz, sz)
		hov := c.area(id+"#"+strconv.Itoa(i), cr)
		if i == *cur {
			c.S.StrokeCircle(cr.X+sz/2, cr.Y+sz/2, sz/2+3, 2, c.Pal.Accent)
		} else if hov {
			c.S.StrokeCircle(cr.X+sz/2, cr.Y+sz/2, sz/2+3, 1, c.Pal.Border)
		}
		c.S.FillCircle(cr.X+sz/2, cr.Y+sz/2, sz/2, col)
		if c.hit(id + "#" + strconv.Itoa(i)) {
			if *cur != i {
				*cur = i
				changed = true
			}
		}
	}
	return changed
}

// Rating 星级评分（点同一颗星可清零）。返回是否变化。
func (c *Ctx) Rating(id string, x, y float32, v *float32, stars int) bool {
	if v == nil || stars <= 0 {
		return false
	}
	p := c.Pal
	changed := false
	sz := float32(20)
	for i := 0; i < stars; i++ {
		hitR := ui.Rect(x+float32(i)*sz, y, sz, sz)
		hov := c.area(id+"#"+strconv.Itoa(i), hitR)
		glyph, col := "★", p.Border
		if float32(i) < *v {
			glyph, col = "★", p.Warn
		}
		if hov {
			col = mix(col, p.Ink, 0.35)
		}
		c.TextMid(hitR, glyph, sz-2, wtSemi, col)
		if c.hit(id + "#" + strconv.Itoa(i)) {
			nv := float32(i + 1)
			if nv == *v {
				nv = 0
			}
			*v = nv
			changed = true
		}
	}
	return changed
}

// Uploader 上传拖放区（虚线框 + 图标 + 说明）。返回本帧是否被点击。
func (c *Ctx) Uploader(id string, r ui.RectF, hint string) bool {
	p := c.Pal
	hov := c.area(id, r)
	bg := p.Card
	if hov {
		bg = mix(p.Card, p.Accent, 0.10)
	}
	c.S.FillRoundRect(r, 10, bg)
	// 虚线描边（一圈短线段）。
	dash := float32(7)
	col := p.Border
	if hov {
		col = p.Accent
	}
	x, y, w, h := r.X, r.Y, r.W, r.H
	for sx := x; sx < x+w; sx += dash * 2 {
		c.S.FillRect(ui.Rect(sx, y, minf(dash, x+w-sx), 1), col)
		c.S.FillRect(ui.Rect(sx, y+h-1, minf(dash, x+w-sx), 1), col)
	}
	for sy := y; sy < y+h; sy += dash * 2 {
		c.S.FillRect(ui.Rect(x, sy, 1, minf(dash, y+h-sy)), col)
		c.S.FillRect(ui.Rect(x+w-1, sy, 1, minf(dash, y+h-sy)), col)
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	c.S.StrokeCircle(cx, cy-10, 12, 1.6, p.Accent)
	c.S.FillRect(ui.Rect(cx-0.8, cy-20, 1.6, 12), p.Accent)
	c.S.FillRect(ui.Rect(cx-5, cy-13, 11, 1.6), p.Accent)
	if hint == "" {
		hint = "点击选择文件，或把文件拖到这里"
	}
	c.TextIn(ui.Rect(r.X, cy+8, r.W, 18), hint, fsSmall, wtRegular, p.InkSub, ui.SurfaceAlignCenter)
	return c.hit(id)
}

// Kbd 一排键帽（键盘快捷键展示），返回总宽度。
func (c *Ctx) Kbd(r ui.RectF, keys []string) float32 {
	p := c.Pal
	x := r.X
	pad := float32(7)
	for _, k := range keys {
		w, _ := c.Measure(k, fsSmall, wtSemi)
		bw := w + pad*2
		br := ui.Rect(x, r.Y, bw, r.H)
		c.S.FillRoundRect(br, 5, p.Card)
		c.S.StrokeRoundRect(br, 5, 1, p.Border)
		c.S.FillRect(ui.Rect(br.X+3, br.Y+br.H-2, br.W-6, 1), p.Border)
		c.TextMid(br, k, fsSmall, wtSemi, p.InkSub)
		x += bw + 5
	}
	return x - r.X
}
