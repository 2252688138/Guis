// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "testing"

// findByKeyTest 按键名在整棵树里找节点（测试用）。
func findByKeyTest(n *Node, key string) *Node {
	if n == nil {
		return nil
	}
	if n.Key == key {
		return n
	}
	for _, c := range n.Children {
		if r := findByKeyTest(c, key); r != nil {
			return r
		}
	}
	return nil
}

// TestMenuSubmenuHit 子菜单项必须能被命中并触发 OnPick。
//
// 子菜单面板画在父面板右外侧（x = 面板宽度 + 4），若父容器 Frame 没把它包进去，
// 命中测试在父容器这一层就因为「点不在我的框里」把整棵子树剪掉：
// 子菜单看得见、点不动（gallery 的 视图 → 主题 → 浅色 就是这个现象）。
func TestMenuSubmenuHit(t *testing.T) {
	picked := ""
	st := NewMenuBar()
	menus := []MenuDef{{Label: "视图", Items: []MenuItem{
		{Label: "案例", Children: []MenuItem{
			{Label: "基础", OnPick: func() { picked = "基础" }},
		}},
		{Label: "全屏切换", OnPick: func() { picked = "全屏" }},
		{Label: "主题", Children: []MenuItem{
			{Label: "深色", Checked: true, OnPick: func() { picked = "深色" }},
			{Label: "浅色", OnPick: func() { picked = "浅色" }},
			{Label: "跟随系统", OnPick: func() { picked = "跟随系统" }},
		}},
	}}}

	oldOpen, oldSub := st.Open, st.Sub
	defer func() { st.Open, st.Sub = oldOpen, oldSub }()
	st.Open = 0
	st.Sub = []int{2}

	SetViewport(1180, 760)
	layer := MenuLayer(st, menus, 0, 40)
	if layer == nil {
		t.Fatal("MenuLayer 返回 nil")
	}
	root := Stack(layer)
	LayoutForTest(root, 1180, 760, "", 1)

	row := findByKeyTest(layer, "menu-浅色")
	if row == nil {
		t.Fatal("子菜单项没有渲染出来")
	}
	x := row.Frame.X + row.Frame.W/2
	y := row.Frame.Y + row.Frame.H/2
	hit := hitTest(root, x, y, 0, &App{})
	if hit == nil || hit.Key != "menu-浅色" {
		got := "<nil>"
		if hit != nil {
			got = hit.Key
		}
		t.Fatalf("子菜单项命中失败：点 (%.0f,%.0f) 命中 %s，子菜单 Frame=%v",
			x, y, got, row.Frame)
	}
	if hit.OnClick == nil {
		t.Fatal("子菜单项没有点击回调")
	}
	hit.OnClick()
	if picked != "浅色" {
		t.Fatalf("点击没有触发 OnPick，picked=%q", picked)
	}
}
