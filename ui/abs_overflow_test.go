// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "testing"

// TestAbsChildKeepsWidth 绝对定位子项不被父宽截断。
//
// 回归点：滑块手柄（9px）套在细轨道（4px）里是常态，旧实现把每个节点的宽都
// 截到父内容宽，手柄 / 刻度线被压成 4px —— 竖滑块看上去「手柄全偏到左侧」，
// 音量面板那种 11px 手柄更是直接被削掉一半。
func TestAbsChildKeepsWidth(t *testing.T) {
	knob := Box().St(St().W(9).H(9).R(4.5).AbsTL(-2.5, 20))
	bar := Box().St(St().W(12).H(1).AbsTL(-4, 27))
	stack := Stack(
		Box().St(St().W(4).H(54).BgC("#333333")),
		bar,
		knob,
	).St(St().W(4).H(54))
	root := Column(stack).St(St().W(40))

	Layout(root, 40, 54, newTestCache())

	if stack.Frame.W != 4 {
		t.Fatalf("轨道宽应为 4，实际 %.1f", stack.Frame.W)
	}
	if knob.Frame.W != 9 || knob.Frame.H != 9 {
		t.Fatalf("手柄应保持 9x9，实际 %.1fx%.1f（被父宽截断）", knob.Frame.W, knob.Frame.H)
	}
	if bar.Frame.W != 12 {
		t.Fatalf("中线刻度应保持 12 宽，实际 %.1f", bar.Frame.W)
	}
	if want := stack.Frame.X - 2.5; knob.Frame.X < want-0.5 || knob.Frame.X > want+0.5 {
		t.Fatalf("手柄应落在轨道左侧 -2.5 处 %.1f，实际 %.1f", want, knob.Frame.X)
	}
	if want := stack.Frame.Y + 20; knob.Frame.Y < want-0.5 || knob.Frame.Y > want+0.5 {
		t.Fatalf("手柄纵向偏移应为 20 → %.1f，实际 %.1f", want, knob.Frame.Y)
	}
}
