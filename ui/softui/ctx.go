// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 立即模式上下文：一块 ui.Surface + 输入状态 + 命中区栈 + 字体缓存。
//
// 每帧流程（全部在 UI 线程，和 ui 节点树一样每帧重建绘制结果）：
//
//	c := softui.New(surf)              // 长期持有，构造一次
//	node := ui.SurfaceNode(surf, *ui.St().W(w).H(h))
//	node.OnClickAt = func(x, y float32) { c.OnPointerDown(x, y); c.OnPointerUp(x, y) }
//	node.OnHoverAt = func(x, y float32) { c.OnPointerMove(x, y, true) }
//
//	c.BeginFrame(dt)                   // 每帧开头：推进时间、结算上一帧的点击/拖动
//	if c.Button("ok", ui.Rect(24, 24, 96, 32), "确定", softui.Primary) { … }
//	c.EndFrame()                       // 每帧结尾：命中区栈交给下一帧结算
//
// 命中采用「上一帧登记、本帧结算」：按下时的命中区来自上一帧的绘制结果，
// 倒查最后一个命中项即为最上层控件（绘制顺序即 z 序），与冒泡规则一致。

import (
	"github.com/2252688138/Guis/internal/text"
	"github.com/2252688138/Guis/ui"
)

// hitArea 一条命中区（立即模式：绘制时登记，点击时倒查）。
type hitArea struct {
	r  ui.RectF
	id string
}

// insideRect 点是否落在矩形内。
func insideRect(r ui.RectF, x, y float32) bool {
	return x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

// KeyEvent 键盘事件（调用方把平台事件映射成它再喂给上下文）。
type KeyEvent struct {
	// Key 非文本按键：backspace / delete / left / right / home / end / enter / tab / esc。
	Key string
	// Rune 可打印字符（> 0 时按输入处理）。
	Rune rune
	// Ctrl / Shift 修饰键。
	Ctrl, Shift bool
}

// fontKey 字体缓存键（字号按 1/4 像素量化）。
type fontKey struct {
	size   int32
	weight int32
}

// editState 单行输入框的可编辑状态。
type editState struct {
	text   string
	caret  int // 光标位置（按 rune 计）
	sel    int // 选择起点（== caret 表示无选择）
	blink  float32
	scroll float32
	synced bool
}

// Ctx 组件库上下文（长期持有，UI 线程独占）。
type Ctx struct {
	// S 绘制目标画布。
	S *ui.Surface
	// Pal 当前配色。
	Pal Palette
	// Scale 字体缩放（默认 ui.UIScale()）。
	Scale float32
	// T 累计时间（秒），驱动闪烁 / 旋转等动画。
	T float32

	mx, my float32
	inside bool
	down   bool

	pendingDown  bool
	pendingUp    bool
	pendingClick bool
	downX, downY float32
	clickX       float32
	clickY       float32

	prev  []hitArea
	hits  []hitArea
	hotID string
	actID string
	click string
	hasPl bool // 本帧是否有一次已结算的点击

	wheel float32

	keys   []KeyEvent
	keysOn bool // 本帧的按键队列是否已被输入框消费
	focus  string

	edits  map[string]*editState
	scroll map[string]float32
	fonts  map[fontKey]*text.Font
	// composing 输入法组字中的预览串（画在光标处，上屏后清空）
	composing string

	// 焦点链（见 focus.go）。
	keyNav     bool
	focusOrder []string
	focusSkip  map[string]bool
	tabOwned   map[string]bool
	seenIDs    map[string]bool
	// pendingInvoke 程序化激活（无障碍 / 自动化）待结算的控件 ID。
	pendingInvoke string

	// 输入法接线（见 ime.go）。
	imeHost  IMEHost
	imeRect  ui.RectF
	imeValid bool
	cand     []string
	candPick func(int)

	// 无障碍语义（见 a11y.go）。
	a11yMeta map[string]a11yMeta
	a11ySnap []A11yItem
}

// New 创建上下文；pal 留空表示深色配色。
func New(s *ui.Surface, pal ...Palette) *Ctx {
	c := &Ctx{
		S: s, Scale: ui.UIScale(),
		edits:    make(map[string]*editState, 8),
		scroll:   make(map[string]float32, 8),
		fonts:    make(map[fontKey]*text.Font, 16),
		a11yMeta: make(map[string]a11yMeta, 32),
	}
	c.initFocus()
	if len(pal) > 0 {
		c.Pal = pal[0]
	} else {
		c.Pal = Dark()
	}
	if c.Scale <= 0 {
		c.Scale = 1
	}
	if c.S != nil {
		c.S.SetBG(c.Pal.BG)
	}
	return c
}

// SetPalette 切换配色（主题切换）。
func (c *Ctx) SetPalette(p Palette) {
	c.Pal = p
	if c.S != nil {
		c.S.SetBG(p.BG)
	}
}

// OnPointerMove 鼠标移动 / 悬停（inside 为是否在画布内）。
func (c *Ctx) OnPointerMove(x, y float32, inside bool) {
	c.mx, c.my, c.inside = x, y, inside
	if !inside {
		c.hotID = ""
	}
}

// OnPointerDown 按下左键。
func (c *Ctx) OnPointerDown(x, y float32) {
	c.mx, c.my, c.inside = x, y, true
	c.down = true
	c.downX, c.downY = x, y
	c.pendingDown = true
}

// OnPointerUp 抬起左键；同一点抬起（位移 < 4px）视为一次点击。
func (c *Ctx) OnPointerUp(x, y float32) {
	c.down = false
	c.mx, c.my, c.inside = x, y, true
	if abs32(x-c.downX) < 4 && abs32(y-c.downY) < 4 {
		c.clickX, c.clickY = x, y
		c.pendingClick = true
	}
	c.pendingUp = true
}

// OnWheel 滚轮（正数向上）。
func (c *Ctx) OnWheel(dy float32) { c.wheel += dy }

// OnKey 键盘事件。
func (c *Ctx) OnKey(ev KeyEvent) { c.keys = append(c.keys, ev) }

// OnInput 直接送入一段文本（剪贴板 / 输入法上屏 / 字符回调）。
//
// 焦点是输入框时直接改它的编辑状态；焦点是自绘控件（终端 / 代码编辑器等
// 自己管光标的组件）时，把字符转成按键事件排队，由控件在绘制时消费。
func (c *Ctx) OnInput(s string) {
	if s == "" {
		return
	}
	st := c.edits[c.focus]
	if st == nil {
		for _, r := range s {
			c.keys = append(c.keys, KeyEvent{Rune: r})
		}
		return
	}
	rs := []rune(st.text)
	st.caret, st.sel = runeSel(st.caret, st.sel)
	rs = append(rs[:st.caret], append([]rune(s), rs[st.sel:]...)...)
	st.caret += len([]rune(s))
	st.sel = st.caret
	st.text = string(rs)
}

// Focus 当前焦点控件的 ID。
func (c *Ctx) Focus() string { return c.focus }

// Active 当前被按住的控件 ID（拖动中的控件）。
func (c *Ctx) Active() string { return c.actID }

// Hot 当前悬停控件 ID。
func (c *Ctx) Hot() string { return c.hotID }

// Dragging 鼠标是否处于按下拖动状态。
func (c *Ctx) Dragging() bool { return c.down && c.actID != "" }

// Down 左键是否处于按下状态（自绘拖动场景：首帧 OnDrag 时补一次按下）。
func (c *Ctx) Down() bool { return c.down }

// Pointer 当前鼠标位置（inside 为是否在画布内）。
func (c *Ctx) Pointer() (x, y float32, inside bool) { return c.mx, c.my, c.inside }

// BeginFrame 结算上一帧的输入，并开始新一帧。
func (c *Ctx) BeginFrame(dt float32) {
	if dt < 0 {
		dt = 0
	}
	c.T += dt
	c.prev = append(c.prev[:0], c.hits...)
	c.hits = c.hits[:0]
	c.hasPl = false
	c.click = ""
	if c.pendingDown {
		c.actID = c.hitAt(c.prev, c.downX, c.downY)
		c.pendingDown = false
	}
	if c.pendingUp {
		if c.pendingClick {
			c.click = c.hitAt(c.prev, c.clickX, c.clickY)
			c.hasPl = c.click != ""
			if c.hasPl {
				// 点击先给焦点：输入框点空白也保留焦点，不做全局清空。
				c.focus = c.click
			}
		}
		c.pendingClick = false
		c.pendingUp = false
		c.actID = ""
	}
	// 焦点链 / 候选条点选 / 程序化激活都要在控件绘制之前结算。
	c.buildFocusOrder()
	if c.pendingInvoke != "" {
		c.click, c.hasPl, c.actID = c.pendingInvoke, true, c.pendingInvoke
		c.pendingInvoke = ""
	}
	c.handleCandidateClick()
	c.handleNavKeys()
	c.hotID = ""
	if c.inside {
		c.hotID = c.hitAt(c.prev, c.mx, c.my)
	}
	for id, st := range c.edits {
		if id != c.focus {
			st.blink = 0
			continue
		}
		st.blink += dt
		if st.blink > 1.06 {
			st.blink = 0
		}
	}
	c.keysOn = false
}

// EndFrame 结束一帧（键盘队列与滚轮量消费完毕即丢弃，避免下一帧重复处理）。
func (c *Ctx) EndFrame() {
	// 帧末收尾：焦点环 → 候选条 → 无障碍快照 → 输入法上报。
	c.drawFocusRing()
	c.drawCandidates()
	c.snapshotA11y()
	c.flushIME()
	c.keys = c.keys[:0]
	c.wheel = 0
}

// hitAt 倒查命中区栈，返回最上层命中控件 ID。
func (c *Ctx) hitAt(hits []hitArea, x, y float32) string {
	for i := len(hits) - 1; i >= 0; i-- {
		if insideRect(hits[i].r, x, y) {
			return hits[i].id
		}
	}
	return ""
}

// area 登记命中区并返回「鼠标是否在它上面」（被按住的控件恒为真）。
func (c *Ctx) area(id string, r ui.RectF) bool {
	c.hits = append(c.hits, hitArea{r: r, id: id})
	if id == c.actID {
		return true
	}
	return c.inside && insideRect(r, c.mx, c.my)
}

// hit 控件在本帧是否被点击（按下与抬起都在它上面）。
func (c *Ctx) hit(id string) bool { return c.hasPl && c.click == id }

// pressed 控件是否正处于按下态。
func (c *Ctx) pressed(id string) bool { return c.actID == id && c.down }

// edit 取（并按需创建）输入框状态。
func (c *Ctx) edit(id string) *editState {
	if id == "" {
		return nil
	}
	st := c.edits[id]
	if st == nil {
		st = &editState{}
		c.edits[id] = st
	}
	return st
}

// abs32 绝对值。
func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// SetComposing 设置输入法组字中的预览串（空串表示取消 / 已上屏）。
//
// 输入框在焦点态会把预览串画在光标处并加下划线，上屏后由 OnInput 插入正文。
func (c *Ctx) SetComposing(s string) {
	c.composing = s
}

// Composing 返回当前组字预览串。
func (c *Ctx) Composing() string { return c.composing }
