// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "testing"

// TestWrapInputCaretLayerKeepsHeight 折行输入框的光标覆盖层不能改变框高。
// 光标走绝对定位后不占流空间，聚焦（画出光标）前后高度必须一致，
// 否则聚焦瞬间整块布局会跳一下。
func TestWrapInputCaretLayerKeepsHeight(t *testing.T) {
	key := "t-wrapcaret"
	fc := newTestCache()
	a := &App{fonts: fc, scrolls: map[string]float32{}}
	prev := currentApp.Swap(a)
	defer currentApp.Store(prev)
	defer cleanupInputPointer(key)

	root := Column(WrapInput(key, "hello", "", 38, nil)).St(St().W(200))
	Layout(root, 200, 200, fc)
	plain := findKey(root, key)
	if plain == nil {
		t.Fatal("找不到折行输入框节点")
	}
	plainH := plain.Frame.H

	SetFocus(key)
	root2 := Column(WrapInput(key, "hello", "", 38, nil)).St(St().W(200))
	Layout(root2, 200, 200, fc)
	focused := findKey(root2, key)
	if focused == nil {
		t.Fatal("聚焦后找不到折行输入框节点")
	}
	if focused.Frame.H != plainH {
		t.Fatalf("聚焦前后框高应一致：%v → %v", plainH, focused.Frame.H)
	}
	SetFocus("")
}
