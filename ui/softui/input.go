// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 单行输入框：纯 CPU 绘制 + 自己维护的编辑状态（光标 / 选择 / 水平滚动）。
//
// 键盘事件由调用方映射成 KeyEvent 喂进来：
//
//	c.OnKey(softui.KeyEvent{Rune: 'a'})                 // 可打印字符
//	c.OnKey(softui.KeyEvent{Key: "backspace"})          // 退格
//	c.OnInput("粘贴的一段文字")                          // 粘贴 / 输入法上屏

import "github.com/2252688138/Guis/ui"

// runeSel 返回有序的选择区间（start <= end）。
func runeSel(caret, sel int) (int, int) {
	if caret <= sel {
		return caret, sel
	}
	return sel, caret
}

// runeLen 字符数（rune 计）。
func runeLen(s string) int { return len([]rune(s)) }

// FocusOn 把焦点给指定控件（点击标签后聚焦输入框等）。
func (c *Ctx) FocusOn(id string) { c.focus = id }

// TextValue 取输入框当前文本（未初始化时为空串）。
func (c *Ctx) TextValue(id string) string {
	if st := c.edits[id]; st != nil {
		return st.text
	}
	return ""
}

// Input 单行输入框，返回本帧「值被修改或回车提交」。
func (c *Ctx) Input(id string, r ui.RectF, text *string, placeholder string) bool {
	if text == nil {
		return false
	}
	hov := c.area(id, r)
	focused := c.focus == id
	st := c.edit(id)
	p := c.Pal
	changed, submitted := false, false

	if !st.synced {
		st.text = *text
		st.caret = runeLen(st.text)
		st.sel = st.caret
		st.synced = true
	} else if !focused && st.text != *text {
		// 外部改了值（程序重置 / 回填），以外部为准。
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
			case ev.Key == "home":
				st.caret, st.sel = 0, 0
			case ev.Key == "end":
				st.caret, st.sel = len(rs), len(rs)
			case ev.Key == "enter":
				submitted = true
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
	rad := clampF(r.H*0.28, 5, 10)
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
	inner := ui.Rect(r.X+pad, r.Y, r.W-2*pad, r.H)
	if inner.W <= 4 {
		return changed || submitted
	}
	f := c.font(fsBody, wtRegular)
	_, th := c.Measure("Ag", fsBody, wtRegular)
	ty := r.Y + (r.H-th)/2

	rs := []rune(st.text)
	if st.caret > len(rs) {
		st.caret = len(rs)
	}
	if st.caret < 0 {
		st.caret = 0
	}
	pw, _ := c.Measure(string(rs[:st.caret]), fsBody, wtRegular)
	avail := inner.W - 2
	if pw-st.scroll > avail {
		st.scroll = pw - avail
	}
	if pw-st.scroll < 0 {
		st.scroll = 0
	}
	tx := inner.X - st.scroll

	if st.text == "" {
		if placeholder != "" {
			c.S.Text(tx, ty, placeholder, ui.SurfaceTextStyle{Font: f, Color: p.Muted, MaxW: inner.W, Ellipsis: true})
		}
	} else {
		stStyle := ui.SurfaceTextStyle{Font: f, Color: p.Ink}
		c.S.Clip(inner, func() { c.S.Text(tx, ty, st.text, stStyle) })
	}
	// 输入法：上报输入框矩形（候选框跟随光标）+ 画组字中预览串。
	if focused {
		c.SetTextInputRect(r) // softui 侧留存，宿主用 SetIMEHost 接到平台层
		if cur := ui.Current(); cur != nil {
			cur.SetTextInputRect(r.X, r.Y, r.W, r.H)
		}
	}
	c.a11y(id, ui.A11yTextField, placeholder, st.text)
	if focused && c.composing != "" {
		cx := tx + pw
		cw, _ := c.Measure(c.composing, fsBody, wtRegular)
		c.S.Clip(inner, func() {
			c.S.Text(cx, ty, c.composing, ui.SurfaceTextStyle{Font: f, Color: p.Accent})
			c.S.FillRect(ui.Rect(cx, ty+th, cw, 1.2), p.Accent)
		})
	} else if focused && st.blink < 0.53 {
		cx := tx + pw
		c.S.Clip(inner, func() { c.S.FillRect(ui.Rect(cx, r.Y+7, 1.6, r.H-14), p.Accent) })
	}
	return changed || submitted
}
