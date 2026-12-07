// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"strconv"
	"testing"
)

// TestMenuPanelNotStretchedBySubmenu 展开高子菜单时，父面板背景不能被子菜单撑高。
//
// holder 为了命中测试会把 Frame 撑到「面板 + 子菜单」的范围，而 Stack 会把没显式设高
// 的子项拉伸到容器高度：父面板背景就会一直拉到子菜单底部，多出一截空白。
func TestMenuPanelNotStretchedBySubmenu(t *testing.T) {
	st := NewMenuBar()
	defer func() { st.Open, st.Sub = -1, nil }()

	subItems := make([]MenuItem, 0, 12)
	for i := 0; i < 12; i++ {
		subItems = append(subItems, MenuItem{Label: "子" + strconv.Itoa(i)})
	}
	items := []MenuItem{
		{Label: "界面案例", Children: subItems},
		{Label: "全屏切换"},
		{Label: "主题"},
	}
	menus := []MenuDef{{Label: "视图", Items: items}}
	st.Open = 0
	st.Sub = []int{0}

	SetViewport(1180, 760)
	layer := MenuLayer(st, menus, 0, 40)
	if layer == nil {
		t.Fatal("MenuLayer 返回 nil")
	}
	LayoutForTest(Stack(layer), 1180, 760, "", 1)

	panel := findByKeyTest(layer, "menupanel-0")
	if panel == nil {
		t.Fatal("父面板没有渲染出来")
	}
	if want := menuHeight(items); panel.Frame.H != want {
		t.Fatalf("父面板被子菜单撑高：got %.0f want %.0f", panel.Frame.H, want)
	}

	sub := findByKeyTest(layer, "menupanel-1")
	if sub == nil {
		t.Fatal("子菜单没有渲染出来")
	}
	if want := menuHeight(subItems); sub.Frame.H != want {
		t.Fatalf("子菜单高度异常：got %.0f want %.0f", sub.Frame.H, want)
	}
}
