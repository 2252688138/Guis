// guis
// Author  : Mr.Shu
// Website : www.cq6k.com

package ui

import "testing"

// TestTableVHeaderPanelFloats 表头下拉面板（列设置 / 列筛选）打开时不能挤动表体。
//
// 回归点：旧实现把面板当成一列内容插进卡片的竖向 Column，面板有多高，下面的
// 表体 / 页脚就被往下推多少 —— 点开列设置，整张表「弹」下去一截。现在面板叠进
// Stack 用绝对定位，依然从表头下方开始，但不占布局高度。
func TestTableVHeaderPanelFloats(t *testing.T) {
	key := "pro-panel-float"
	TableResetState(key)
	defer TableResetState(key)

	fc := newTestCache()
	prev := currentApp.Swap(&App{fonts: fc})
	defer currentApp.Store(prev)

	cfg := TableVConfig{
		Key: key, Headers: []string{"名称", "状态"}, Widths: []float32{0, 120},
		RowH: 30, Height: 200, Count: 6, ColMenu: true,
		Row: func(i int) []*Node { return []*Node{Text(itox(i) + " 行"), Text("正常")} },
	}

	root := Column(TableV(cfg)).St(St().W(480).H(600))
	currentApp.Load().root = root
	Layout(root, 480, 600, fc)

	body := findKey(root, key)
	hd := findKey(root, key+"-hd")
	if body == nil || hd == nil {
		t.Fatal("找不到表体或表头节点")
	}
	closedY, closedH := body.Frame.Y, body.Frame.H

	// 打开列设置面板：面板要出现，但表体位置 / 高度不变。
	tablePanel[key] = tablePanelCols
	root.Children[0] = TableV(cfg)
	Layout(root, 480, 600, fc)

	panel := findKey(root, key+"-hdpanel")
	if panel == nil {
		t.Fatal("面板展开后应渲染出下拉面板")
	}
	if panel.Frame.H <= 0 || panel.Frame.W <= 0 {
		t.Fatalf("面板尺寸无效: %.0fx%.0f", panel.Frame.W, panel.Frame.H)
	}
	if body = findKey(root, key); body == nil {
		t.Fatal("面板展开后表体节点丢失")
	}
	if body.Frame.Y != closedY || body.Frame.H != closedH {
		t.Fatalf("面板展开后表体被挤动：Y %.1f→%.1f，H %.1f→%.1f",
			closedY, body.Frame.Y, closedH, body.Frame.H)
	}
	if panel.Frame.Y != body.Frame.Y {
		t.Fatalf("面板应贴着表体顶部悬浮：面板 Y=%.1f 表体 Y=%.1f", panel.Frame.Y, body.Frame.Y)
	}

	// 关闭面板后应回到无面板形态（卡片结构不残留 Stack 包层）。
	delete(tablePanel, key)
	root.Children[0] = TableV(cfg)
	Layout(root, 480, 600, fc)
	if findKey(root, key+"-hdpanel") != nil {
		t.Fatal("面板关闭后不应再有下拉面板节点")
	}

	// 空表 / 加载中（没有表体节点）时面板也要能弹出：锚点只依赖表头与分隔线。
	emptyCfg := cfg
	emptyCfg.Count = 0
	tablePanel[key] = tablePanelCols
	root.Children[0] = TableV(emptyCfg)
	Layout(root, 480, 600, fc)
	if findKey(root, key+"-hdpanel") == nil {
		t.Fatal("空表时下拉面板也应弹出")
	}
}
