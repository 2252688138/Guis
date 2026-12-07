// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 焦点链（Tab 遍历）。
//
// 立即模式没有常驻控件树，焦点顺序直接取自「上一帧的命中区登记顺序」：绘制顺序即 z 序，
// 也就是视觉上的阅读顺序，和 GPU 端 FocusNext 的语义一致。
//
//   - 装饰性命中区用 SkipFocus 排除；自己消费 Tab 的自绘控件（代码编辑器缩进）用 OwnTab 声明；
//   - 鼠标点击设焦点但不显示焦点环，按过 Tab 之后才显示（FocusVisible 语义）；
//   - 焦点控件上按 Enter / 空格 等价于点击它（输入框与自管光标的控件除外）。

import (
	"github.com/2252688138/Guis/ui"
)

// 焦点环内缩 / 线宽（逻辑像素）。
const (
	focusRingInset = 1.5
	focusRingWidth = 1.6
	focusRingRad   = 7.0
)

// initFocus 建焦点链所需容器（New 里调用一次）。
func (c *Ctx) initFocus() {
	c.focusSkip = make(map[string]bool, 8)
	c.tabOwned = make(map[string]bool, 8)
	c.seenIDs = make(map[string]bool, 32)
}

// SkipFocus 声明该 ID 不参与 Tab 焦点链（纯装饰 / 只做悬停的命中区）。
func (c *Ctx) SkipFocus(id string) {
	if c.focusSkip != nil {
		c.focusSkip[id] = true
	}
}

// OwnTab 声明该控件自己消费 Tab（代码编辑器缩进、终端补全等），焦点链不再用它切焦点。
func (c *Ctx) OwnTab(id string) {
	if c.tabOwned != nil {
		c.tabOwned[id] = true
	}
}

// FocusID 当前焦点控件 ID。
func (c *Ctx) FocusID() string { return c.focus }

// KeyboardNav 最近一次焦点变化是否来自键盘（决定是否显示焦点环）。
func (c *Ctx) KeyboardNav() bool { return c.keyNav }

// FocusRingVisible 焦点环本帧是否可见（键盘操作后且焦点有命中区）。
func (c *Ctx) FocusRingVisible() bool {
	if !c.keyNav || c.focus == "" {
		return false
	}
	_, ok := c.hitRect(c.focus)
	return ok
}

// FocusNext 焦点后移一项（模态框自己接 Tab 时用）。
func (c *Ctx) FocusNext() { c.moveFocus(1) }

// FocusPrev 焦点前移一项。
func (c *Ctx) FocusPrev() { c.moveFocus(-1) }

// buildFocusOrder 用上一帧的命中区重建焦点顺序（去重，跳过 SkipFocus）。
func (c *Ctx) buildFocusOrder() {
	c.focusOrder = c.focusOrder[:0]
	if c.seenIDs == nil {
		c.seenIDs = make(map[string]bool, 32)
	} else {
		for k := range c.seenIDs {
			delete(c.seenIDs, k)
		}
	}
	for _, a := range c.prev {
		if a.id == "" || c.focusSkip[a.id] || c.seenIDs[a.id] {
			continue
		}
		c.seenIDs[a.id] = true
		c.focusOrder = append(c.focusOrder, a.id)
	}
}

// moveFocus 按方向移动焦点；dir>0 向后，dir<0 向前，越界循环。
func (c *Ctx) moveFocus(dir int) {
	if len(c.focusOrder) == 0 {
		c.buildFocusOrder()
	}
	n := len(c.focusOrder)
	if n == 0 {
		return
	}
	idx := -1
	for i, id := range c.focusOrder {
		if id == c.focus {
			idx = i
			break
		}
	}
	next := 0
	switch {
	case idx < 0 && dir > 0:
		next = 0
	case idx < 0:
		next = n - 1
	default:
		next = ((idx+dir)%n + n) % n
	}
	c.focus = c.focusOrder[next]
	c.keyNav = true
}

// handleNavKeys 结算焦点链相关按键（Tab / Shift+Tab / Esc / Enter / 空格）。
//
// 在 BeginFrame 里、控件绘制之前调用：命中的事件从队列里摘掉，控件看不到它们。
func (c *Ctx) handleNavKeys() {
	if len(c.keys) == 0 {
		return
	}
	kept := c.keys[:0]
	for _, ev := range c.keys {
		switch {
		case ev.Key == "tab" && ev.Rune == 0 && !c.tabOwned[c.focus]:
			if ev.Shift {
				c.moveFocus(-1)
			} else {
				c.moveFocus(1)
			}
			continue // Tab 已被焦点链消费
		case ev.Key == "esc":
			if c.focus != "" {
				c.focus = ""
				c.keyNav = false
			}
		case (ev.Key == "enter" || ev.Key == " " || ev.Rune == ' ') && c.focusActivatable():
			// 焦点控件上回车 / 空格 == 点一下（输入框与自管光标的控件不在其列）。
			c.click = c.focus
			c.hasPl = true
			c.actID = c.focus
			continue
		}
		kept = append(kept, ev)
	}
	c.keys = kept
}

// focusActivatable 焦点是否落在「可以按回车激活」的控件上。
func (c *Ctx) focusActivatable() bool {
	if c.focus == "" || c.edits[c.focus] != nil || c.tabOwned[c.focus] {
		return false
	}
	for _, id := range c.focusOrder {
		if id == c.focus {
			return true
		}
	}
	return false
}

// hitRect 取本帧某 ID 的命中区（同 ID 多次登记时取最后一个 = 最上层）。
func (c *Ctx) hitRect(id string) (ui.RectF, bool) {
	for i := len(c.hits) - 1; i >= 0; i-- {
		if c.hits[i].id == id {
			return c.hits[i].r, true
		}
	}
	for i := len(c.prev) - 1; i >= 0; i-- {
		if c.prev[i].id == id {
			return c.prev[i].r, true
		}
	}
	return ui.RectF{}, false
}

// FocusRing 在矩形外圈画焦点环（自定义控件可以直接调；帧末也会自动补一次）。
func (c *Ctx) FocusRing(r ui.RectF) {
	if c.S == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	rr := ui.Rect(r.X-focusRingInset, r.Y-focusRingInset,
		r.W+focusRingInset*2, r.H+focusRingInset*2)
	c.S.StrokeRoundRect(rr, focusRingRad, focusRingWidth, c.Pal.Accent)
}

// drawFocusRing 帧末给焦点控件补焦点环（只在键盘操作后显示）。
func (c *Ctx) drawFocusRing() {
	if !c.keyNav || c.focus == "" {
		return
	}
	if r, ok := c.hitRect(c.focus); ok {
		c.FocusRing(r)
	}
}
