// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"sync"
	"time"
)

// 输入控件的指针与光标交互：按下定位光标 → 拖动选字 → 双击全选，以及光标闪烁节奏。
//
// 几个容易踩的坑：
//  1. 框架在「按下帧」就会回调 OnDrag，直接按坐标改光标的话，一次原地点击
//     也会从按下点拉出一段选区（「点一下就把中间到末尾选中了」）；
//  2. 拖选阈值一律用「窗口坐标」比较（PressPos / MousePos）：OnDrag 的回调参数是
//     节点局部坐标，节点在滚动容器里时会带上滚动偏移，两个坐标系混用同样会误判；
//  3. 光标闪烁要从最近一次交互（点击 / 输入 / 移动光标）开始按系统间隔计时，
//     而不是跟着全局动画时间走 —— 否则点完的一瞬间相位是随机的，看起来忽快忽慢。

const (
	// textClickWindowMs 双击判定窗口（毫秒）。
	textClickWindowMs = 500
	// textClickSlop 连击允许的位置偏差（px，窗口坐标）。
	textClickSlop = 6
	// inputDragSlop 按下后位移不超过该值（px）不算拖选。
	// 取 6px 而不是 3px：普通点击时手的抖动也会有 3~5px，太灵敏就会
	// 「点一下就把一个字到末尾选中」。
	inputDragSlop = 6
)

// textClickRec 一个控件的连击记录。
type textClickRec struct {
	at    time.Time
	count int
	x, y  float32
}

// textClicks 各输入控件的连击计数（按节点 Key）。
var textClicks = map[string]*textClickRec{}

// inputPressAt 各输入控件按下点的窗口坐标（拖选阈值判定用）。
var inputPressAt = map[string][2]float32{}

// inputBlinkAt 各输入控件光标闪烁的计时锚点（最近一次交互时刻）。
var inputBlinkAt = map[string]time.Time{}

// inputBlinkMu 保护 inputBlinkAt / inputBlinkTimer（定时器在独立 goroutine 回调）。
var (
	inputBlinkMu    sync.Mutex
	inputBlinkTimer = map[string]*time.Timer{}
)

// noteInputBlink 记录一次交互（点击 / 输入 / 移动光标）：光标立刻恢复显示并
// 从此刻重新计时，停手后才开始闪烁（与系统输入框的手感一致）。
func noteInputBlink(key string) {
	if key == "" {
		return
	}
	inputBlinkMu.Lock()
	inputBlinkAt[key] = time.Now()
	// 相位重置：撤掉按旧相位排的切换闹钟，下一次渲染按新相位重排
	if t, ok := inputBlinkTimer[key]; ok {
		t.Stop()
		delete(inputBlinkTimer, key)
	}
	inputBlinkMu.Unlock()
	RequestRedraw()
}

// inputCaretVisible 当前是否该显示光标：从最近一次交互开始，
// 按系统闪烁间隔明暗交替。
func inputCaretVisible(key string) bool {
	inputBlinkMu.Lock()
	at, ok := inputBlinkAt[key]
	inputBlinkMu.Unlock()
	if !ok {
		return true
	}
	scheduleCaretBlink(key)
	ms := caretBlinkMillis()
	return (time.Since(at).Milliseconds()/ms)%2 == 0
}

// scheduleCaretBlink 在下一个明暗切换点请求一次重绘。
//
// 光标是装饰动画，走的是 8~12Hz 低频重绘；直接拿它当相位时钟的话，
// 530ms 的切换误差会达到 ±125ms，看起来“忽快忽慢、亮得长短不一”。
// 这里按切换点精确定时嗹醒一帧，低频刷新只做兜底。
func scheduleCaretBlink(key string) {
	if key == "" {
		return
	}
	inputBlinkMu.Lock()
	if _, ok := inputBlinkTimer[key]; ok || inputBlinkAt[key].IsZero() {
		inputBlinkMu.Unlock()
		return
	}
	ms := caretBlinkMillis()
	remain := ms - time.Since(inputBlinkAt[key]).Milliseconds()%ms
	inputBlinkTimer[key] = time.AfterFunc(time.Duration(remain)*time.Millisecond, func() {
		inputBlinkMu.Lock()
		delete(inputBlinkTimer, key)
		inputBlinkMu.Unlock()
		RequestRedraw()
	})
	inputBlinkMu.Unlock()
}

// noteTextPress 记录一次按下并返回连击次数（1=单击、2=双击、3=三击）。
func noteTextPress(key string, x, y float32) int {
	now := time.Now()
	rec := textClicks[key]
	if rec == nil {
		rec = &textClickRec{}
		textClicks[key] = rec
	}
	dx, dy := x-rec.x, y-rec.y
	if rec.count > 0 && now.Sub(rec.at) <= textClickWindowMs*time.Millisecond &&
		dx*dx+dy*dy <= textClickSlop*textClickSlop {
		rec.count++
		if rec.count > 3 {
			rec.count = 3
		}
	} else {
		rec.count = 1
	}
	rec.at, rec.x, rec.y = now, x, y
	return rec.count
}

// textPressCount 最近一次按下的连击次数（没有按下记录时返回 0）。
func textPressCount(key string) int {
	if rec := textClicks[key]; rec != nil {
		return rec.count
	}
	return 0
}

// noteInputPress 记录按下点（窗口坐标）。
func noteInputPress(key string, x, y float32) { inputPressAt[key] = [2]float32{x, y} }

// inputDragMoved 判断指针是否已离开按下点超过阈值（窗口坐标比较）。
//
// 没有按下点记录时用当前点补记起点并返回 false：第一次 OnDrag 只当「确认按下」。
func inputDragMoved(key string, x, y float32) bool {
	p, ok := inputPressAt[key]
	if !ok {
		inputPressAt[key] = [2]float32{x, y}
		return false
	}
	dx, dy := x-p[0], y-p[1]
	return dx*dx+dy*dy > inputDragSlop*inputDragSlop
}

// bindInputPointer 给输入类控件接上「按下定位 → 拖动选字 → 双击全选」。
//
// caretAt 把节点内坐标换算成光标下标；sync 把状态写回（含 onChange 与重绘），
// syncDrag 用于拖选过程中的写回（传 nil 表示与 sync 相同）。
func bindInputPointer(n *Node, key string, sel *TextSel, caretAt func(px, py float32) int,
	sync func(), syncDrag func()) {
	if syncDrag == nil {
		syncDrag = sync
	}
	n.OnPress = func() {
		inputDragged[key] = false
		// 按下即获焦：拖选过程中就要显示高亮（未聚焦只画纯文本）
		SetFocus(key)
		x, y := PressPos()
		noteInputPress(key, x, y)
		noteInputBlink(key)
		if noteTextPress(key, x, y) >= 2 {
			// 双击：全选整段文本
			sel.SelectAll()
			sync()
			return
		}
		pos := caretAtPoint(key, caretAt, x, y, sel.Caret)
		sel.Anchor, sel.Caret = pos, pos
		sync()
	}
	n.OnDrag = func(x, y float32) {
		// 双击之后的拖动不再参与选字（保持全选）
		if textPressCount(key) >= 2 {
			return
		}
		// 位移没过阈值：按下帧的 OnDrag 只是「确认按下」，不能当成拖选
		mx, my := MousePos()
		if !inputDragMoved(key, mx, my) {
			return
		}
		inputDragged[key] = true
		sel.Caret = caretAt(x, y)
		sel.Clamp()
		noteInputBlink(key)
		syncDrag()
	}
	n.OnClick = func() {
		SetFocus(key)
		// 刚拖选完的松手：OnClick 总会在 mouseup 后触发一次，不能在这里折叠选区
		if inputDragged[key] {
			inputDragged[key] = false
			return
		}
		// 双击：保持全选（按下时已经选好，这里再确认一次，避免被折叠）
		if textPressCount(key) >= 2 {
			sel.SelectAll()
			sync()
			return
		}
		x, y := ClickPos()
		// 抬起点与按下点几乎重合（同一次点击）：保持按下时的定位，不要再动光标，
		// 否则按下 / 抬起两次换算的微小差异会让光标在两处之间来回跳。
		px, py := PressPos()
		dx, dy := x-px, y-py
		if dx*dx+dy*dy <= inputDragSlop*inputDragSlop {
			sync()
			return
		}
		pos := caretAtPoint(key, caretAt, x, y, sel.Caret)
		sel.SetCaret(pos, false)
		sync()
	}
}
