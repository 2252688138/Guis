// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"testing"
	"time"
)

// TestInputCaretBlinkPhase 光标闪烁相位：按系统间隔明暗交替，交互后立刻可见。
func TestInputCaretBlinkPhase(t *testing.T) {
	key := "t-blink"
	defer cleanupInputPointer(key)

	ms := caretBlinkMillis()
	if ms < 100 || ms > 2000 {
		t.Fatalf("系统闪烁间隔异常：%d ms", ms)
	}

	setAt := func(at time.Time) {
		inputBlinkMu.Lock()
		inputBlinkAt[key] = at
		if tm, ok := inputBlinkTimer[key]; ok {
			tm.Stop()
			delete(inputBlinkTimer, key)
		}
		inputBlinkMu.Unlock()
	}

	noteInputBlink(key)
	if !inputCaretVisible(key) {
		t.Fatal("交互后光标应立即可见")
	}

	// 一个闪烁间隔之后：应隐去（后半周期）
	setAt(time.Now().Add(-time.Duration(ms+10) * time.Millisecond))
	if inputCaretVisible(key) {
		t.Fatal("半个周期后光标应隐去")
	}

	// 两个间隔之后：应重新可见
	setAt(time.Now().Add(-time.Duration(ms*2+10) * time.Millisecond))
	if !inputCaretVisible(key) {
		t.Fatal("一个完整周期后光标应重新可见")
	}
}
