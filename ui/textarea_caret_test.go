// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "testing"

// TestTextareaClickKeepsCaret 多行输入框点击文字中间：光标必须停在点击处，
// 且下一帧重建后依然停在那里（不能回弹到末尾把中间到末尾整段选中）。
//
// 回归：Textarea 只把光标写进 textareaCaret，而 inputTextSel 读的是 inputCaret，
// 于是每次重建选区状态时光标都退回「默认末尾」，anchor 却留在点击处 ——
// 表现就是「点中间却选中中间到末尾」。
func TestTextareaClickKeepsCaret(t *testing.T) {
	key := "t-ta-caret"
	value := "line one\nline two"
	fc := newTestCache()
	a := &App{fonts: fc, scrolls: map[string]float32{}}
	prev := currentApp.Swap(a)
	defer currentApp.Store(prev)
	defer cleanupInputPointer(key)
	defer delete(textareaCaret, key)

	root := Column(Textarea(key, value, "", 96, nil)).St(St().W(300))
	Layout(root, 300, 120, fc)
	a.root = root
	ta := findKey(root, key)
	if ta == nil {
		t.Fatal("找不到多行输入节点")
	}

	px := ta.Frame.X + 12 + 30
	py := ta.Frame.Y + 8 + 10
	pressAt(a, px, py)
	ta.OnPress()
	want := textareaCaret[key]
	if want == len([]rune(value)) || want == 0 {
		t.Fatalf("点击第一行中间应定位到文本内部，实际 caret=%d", want)
	}
	if inputAnchor[key] != want || inputCaret[key] != want {
		t.Fatalf("点击后不应有选区：anchor=%d caret=%d want=%d", inputAnchor[key], inputCaret[key], want)
	}

	// 下一帧：重建组件树，光标不能回弹
	root2 := Column(Textarea(key, value, "", 96, nil)).St(St().W(300))
	Layout(root2, 300, 120, fc)
	if inputCaret[key] != want {
		t.Fatalf("重建后光标回弹：caret=%d want=%d", inputCaret[key], want)
	}
	if inputAnchor[key] != want {
		t.Fatalf("重建后出现了选区：anchor=%d caret=%d", inputAnchor[key], inputCaret[key])
	}
}
