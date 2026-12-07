// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "testing"

// 输入类控件的指针回归：原地点击不能拉出选区、拖动才选区、双击全选。
//
// 背景：框架在「按下帧」就会回调 OnDrag，旧实现直接按坐标改光标，于是
// 一次原地点击也会从按下点拉出一段选区（表现为「点一下就把前面几个字选中了」）；
// 同时双击没有任何处理，选不中整段文本。

func cleanupInputPointer(key string) {
	delete(inputCaret, key)
	delete(inputAnchor, key)
	delete(textEditHandlers, key)
	delete(textClicks, key)
	delete(inputPressAt, key)
	delete(inputDragged, key)
	delete(inputSubmit, key)
	inputBlinkMu.Lock()
	if t, ok := inputBlinkTimer[key]; ok {
		t.Stop()
		delete(inputBlinkTimer, key)
	}
	delete(inputBlinkAt, key)
	inputBlinkMu.Unlock()
}

// pressAt 模拟一次按下：按下点与当前鼠标位置一致（真实场景里没有移动）。
func pressAt(a *App, x, y float32) {
	a.pressX, a.pressY = x, y
	a.mouseX, a.mouseY = x, y
}

// moveTo 模拟鼠标移动，供 OnDrag 的阈值判定使用（阈值按窗口坐标比较）。
func moveTo(a *App, x, y float32) {
	a.mouseX, a.mouseY = x, y
}

// TestInputPressFrameDragKeepsCaret 按下帧的 OnDrag 与按下点重合：不得改选区。
func TestInputPressFrameDragKeepsCaret(t *testing.T) {
	key := "t-pressframe"
	value := "hello world"
	a, _, in := inputCaretFixture(t, key, value, func(s string) { value = s })
	prev := currentApp.Swap(a)
	defer currentApp.Store(prev)
	defer cleanupInputPointer(key)

	px := in.Frame.X + 12 + 40
	py := in.Frame.Y + in.Frame.H/2
	pressAt(a, px, py)
	in.OnPress()
	pos := inputCaret[key]
	if pos == 0 || pos == len([]rune(value)) {
		t.Fatalf("按下点应落在文本中间，实际光标 %d", pos)
	}
	if inputAnchor[key] != pos {
		t.Fatalf("按下后不应有选区：anchor=%d caret=%d", inputAnchor[key], pos)
	}

	// 按下帧：鼠标仍停在按下点
	in.OnDrag(px-in.Frame.X, py-in.Frame.Y)
	if inputAnchor[key] != inputCaret[key] {
		t.Fatalf("原地 OnDrag 不应拉出选区：anchor=%d caret=%d", inputAnchor[key], inputCaret[key])
	}

	// 真的拖开：这才形成选区
	moveTo(a, px+50, py)
	in.OnDrag(px-in.Frame.X+50, py-in.Frame.Y)
	if inputAnchor[key] == inputCaret[key] {
		t.Fatal("拖动后应形成选区")
	}
}

// TestInputClickKeepsPressCaret 抬起点与按下点重合时不能二次定位光标。
func TestInputClickKeepsPressCaret(t *testing.T) {
	key := "t-clickkeep"
	value := "hello world"
	a, _, in := inputCaretFixture(t, key, value, func(s string) { value = s })
	prev := currentApp.Swap(a)
	defer currentApp.Store(prev)
	defer cleanupInputPointer(key)

	px := in.Frame.X + 12 + 60
	py := in.Frame.Y + in.Frame.H/2
	pressAt(a, px, py)
	a.clickX, a.clickY = px, py
	in.OnPress()
	want := inputCaret[key]
	in.OnClick()
	if inputCaret[key] != want || inputAnchor[key] != want {
		t.Fatalf("单击后光标应保持在按下点 %d，实际 anchor=%d caret=%d",
			want, inputAnchor[key], inputCaret[key])
	}
}

// TestInputDoubleClickSelectsAll 双击全选整段，且抬起后的 OnClick 不能折叠选区。
func TestInputDoubleClickSelectsAll(t *testing.T) {
	key := "t-dblclick"
	value := "hello world"
	a, _, in := inputCaretFixture(t, key, value, func(s string) { value = s })
	prev := currentApp.Swap(a)
	defer currentApp.Store(prev)
	defer cleanupInputPointer(key)

	px := in.Frame.X + 12 + 30
	py := in.Frame.Y + in.Frame.H/2
	pressAt(a, px, py)
	a.clickX, a.clickY = px, py

	in.OnPress() // 第一次按下：定位
	in.OnPress() // 第二次按下：双击 → 全选
	if inputAnchor[key] != 0 || inputCaret[key] != len([]rune(value)) {
		t.Fatalf("双击应全选：anchor=%d caret=%d", inputAnchor[key], inputCaret[key])
	}

	in.OnClick() // 抬起：保持全选
	if inputAnchor[key] != 0 || inputCaret[key] != len([]rune(value)) {
		t.Fatalf("双击抬起后选区被折叠：anchor=%d caret=%d", inputAnchor[key], inputCaret[key])
	}
}
