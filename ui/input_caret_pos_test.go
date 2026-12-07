// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "testing"

// TestInputCaretLayerPosition 光标覆盖层的横向位置要跟文本排版对齐：
// 光标停在第 i 个字符后时，它应该落在「文本起点 + 前 i 个字符的宽度」处。
func TestInputCaretLayerPosition(t *testing.T) {
	key := "t-caretpos"
	fc := newTestCache()
	a := &App{fonts: fc, scrolls: map[string]float32{}}
	prev := currentApp.Swap(a)
	defer currentApp.Store(prev)
	defer cleanupInputPointer(key)

	SetFocus(key)
	inputCaret[key] = 5
	inputAnchor[key] = 5
	root := Column(Input(key, "hello world", "", nil)).St(St().W(300))
	Layout(root, 300, 60, fc)

	in := findKey(root, key)
	if in == nil {
		t.Fatal("找不到输入框节点")
	}
	var caret *Node
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil || caret != nil {
			return
		}
		if n.Kind == KBox && n.Style.PosAbs && n.Style.Width == 1.5 && n.Frame.H > 10 && n.Frame.H < 20 {
			caret = n
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(in)
	if caret == nil {
		t.Fatal("没有找到光标覆盖层（光标应绝对定位画在文本之上）")
	}
	want := in.Frame.X + 12 + TextWidth("hello", 13, 400)
	if d := caret.Frame.X - want; d > 1 || d < -1 {
		t.Fatalf("光标横向位置偏差 %.1f（实际 %.1f，期望 %.1f）", d, caret.Frame.X, want)
	}
}
