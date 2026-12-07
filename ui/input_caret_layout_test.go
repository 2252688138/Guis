// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "testing"

// TestTextareaDoubleClickSelectsAll 多行输入框同样支持双击全选。
func TestTextareaDoubleClickSelectsAll(t *testing.T) {
	key := "t-ta-dbl"
	value := "line one\nline two"
	fc := newTestCache()
	a := &App{fonts: fc, scrolls: map[string]float32{}}
	prev := currentApp.Swap(a)
	defer currentApp.Store(prev)
	defer cleanupInputPointer(key)
	defer delete(textareaCaret, key)

	root := Column(Textarea(key, value, "", 96, func(s string) { value = s })).St(St().W(300))
	Layout(root, 300, 120, fc)
	ta := findKey(root, key)
	if ta == nil {
		t.Fatal("找不到多行输入节点")
	}

	a.pressX, a.pressY = ta.Frame.X+20, ta.Frame.Y+18
	ta.OnPress()
	ta.OnPress()
	if inputAnchor[key] != 0 || textareaCaret[key] != len([]rune(value)) {
		t.Fatalf("多行输入双击应全选：anchor=%d caret=%d", inputAnchor[key], textareaCaret[key])
	}
}

// TestInputCaretNotInFlow 光标必须是绝对定位覆盖层。
//
// 旧实现把光标当成 Row 里的一个 1.5px 方块插在文本中间，右侧文字被整体
// 推开一个光标宽度，光标一闪烁文字就左右乱跳。
func TestInputCaretNotInFlow(t *testing.T) {
	key := "t-caretflow"
	fc := newTestCache()
	a := &App{fonts: fc, scrolls: map[string]float32{}}
	prev := currentApp.Swap(a)
	defer currentApp.Store(prev)
	defer cleanupInputPointer(key)

	SetFocus(key)
	root := Column(Input(key, "hello world", "", nil)).St(St().W(300).Padding(10))
	Layout(root, 300, 60, fc)

	in := findKey(root, key)
	if in == nil {
		t.Fatal("找不到输入框节点")
	}
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil {
			return
		}
		if n.Kind == KBox && n.Frame.W > 0 && n.Frame.W <= 2 && !n.Style.PosAbs {
			t.Fatalf("出现流内窄条节点（宽 %.1f），光标应为绝对定位覆盖层", n.Frame.W)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(in)
}
