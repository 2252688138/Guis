// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

import (
	"testing"

	"github.com/2252688138/Guis/ui"
)

// TestRenderExtraWidgets 补全的表单 / 导航 / 浮层组件全部画一遍：
// 不 panic、有光栅产出，且状态指针按预期被改写。
func TestRenderExtraWidgets(t *testing.T) {
	c := newTestCtx(960, 720)

	txt := "第一行\n第二行"
	area := "多行文本"
	drop := 1
	num := float32(3)
	color := 0
	rate := float32(2)
	page := 2
	colOpen := true
	sel := ""
	open := map[string]bool{"src": true}
	tree := []TreeNode{
		{Key: "src", Label: "src", Children: []TreeNode{
			{Key: "main", Label: "main.go"},
			{Key: "ui", Label: "ui.go"},
		}},
		{Key: "doc", Label: "docs", Children: []TreeNode{{Key: "readme", Label: "README.md"}}},
	}
	modalOK := false
	closeAlert := false
	drawerClosed := false

	// 第一帧：登记命中区。
	frame(c, func() {
		c.TextBox("tb", ui.Rect(20, 20, 260, 52), "用户名", &area, "请输入")
		c.TextArea("ta", ui.Rect(20, 82, 260, 92), &txt, "多行输入…")
		c.Search("se", ui.Rect(300, 20, 240, 34), &area, "搜索")
		c.Dropdown("dp", ui.Rect(300, 66, 240, 52), "选择", []string{"概览", "明细", "设置"}, &drop)
		c.Stepper("st", ui.Rect(560, 20, 160, 34), &num, 0, 10, 1, "个")
		c.ColorSwatches("cs", ui.Rect(560, 66, 220, 28), []string{"#4c8dff", "#28c76f", "#ffab2e"}, &color)
		c.Rating("rt", 560, 108, &rate, 5)
		c.Uploader("up", ui.Rect(300, 132, 240, 92), "")
		c.Kbd(ui.Rect(560, 132, 300, 24), []string{"Ctrl", "S"})

		c.Collapse("cl", ui.Rect(20, 190, 320, 44), "账号设置", "开关 / 单选 / 滑块", &colOpen)
		c.Steps("sp", ui.Rect(20, 244, 620, 46), []string{"填表", "校验", "提交"}, 1)
		c.Alert("al", ui.Rect(20, 300, 620, 54), "保存成功", "配置已写入本地文件", AlertOK)
		c.Pagination("pg", ui.Rect(20, 364, 300, 30), &page, 12)
		c.Breadcrumb(ui.Rect(340, 364, 300, 24), []string{"首页", "组件", "导航"})
		c.Menu("mn", ui.Rect(660, 364, 200, 130), []string{"复制", "粘贴", "-", "删除"})
		c.Tree("tr", ui.Rect(20, 404, 320, 200), tree, &sel, open)

		c.Tooltip("tp", ui.Rect(660, 520, 80, 30), "这是一条提示", true)
		c.SkeletonBlock(ui.Rect(20, 620, 300, 80))
		c.ProgressRing(680, 600, 40, 8, 0.68, "")
		c.Empty(ui.Rect(380, 610, 260, 100), "▤", "暂无数据", "试试调整筛选条件")
	})

	// 点击「+」步进器 → 值 +1。
	c.OnPointerMove(720, 36, true)
	c.OnPointerDown(720, 36)
	c.OnPointerUp(720, 36)
	frame(c, func() { c.Stepper("st", ui.Rect(560, 20, 160, 34), &num, 0, 10, 1, "个") })
	frame(c, func() { c.Stepper("st", ui.Rect(560, 20, 160, 34), &num, 0, 10, 1, "个") })
	if num <= 3 {
		t.Fatalf("步进器加号未生效：%v", num)
	}

	// 点击分页「›」→ 页码 +1（先画一帧备好命中区，再点击）。
	frame(c, func() { c.Pagination("pg", ui.Rect(20, 364, 300, 30), &page, 12) })
	c.OnPointerMove(320, 379, true)
	c.OnPointerDown(320, 379)
	c.OnPointerUp(320, 379)
	frame(c, func() { c.Pagination("pg", ui.Rect(20, 364, 300, 30), &page, 12) })
	frame(c, func() { c.Pagination("pg", ui.Rect(20, 364, 300, 30), &page, 12) })
	if page != 3 {
		t.Fatalf("分页下一页未生效：page=%d", page)
	}

	// 点击下拉字段 → 展开（同样先备命中区）。
	frame(c, func() {
		c.Dropdown("dp", ui.Rect(300, 66, 240, 52), "选择", []string{"概览", "明细", "设置"}, &drop)
	})
	c.OnPointerMove(320, 92, true)
	c.OnPointerDown(320, 92)
	c.OnPointerUp(320, 92)
	frame(c, func() {
		c.Dropdown("dp", ui.Rect(300, 66, 240, 52), "选择", []string{"概览", "明细", "设置"}, &drop)
	})
	if !popOpen["dp"] {
		t.Fatalf("下拉框点击后未展开")
	}
	// 点第二项 → 选中下标 1 且收起。
	c.OnPointerMove(320, 66+17+34+4+8+30+15, true)
	c.OnPointerDown(320, 66+17+34+4+8+30+15)
	c.OnPointerUp(320, 66+17+34+4+8+30+15)
	frame(c, func() {
		c.Dropdown("dp", ui.Rect(300, 66, 240, 52), "选择", []string{"概览", "明细", "设置"}, &drop)
	})
	if drop != 1 {
		t.Fatalf("下拉选项未生效：drop=%d", drop)
	}
	if popOpen["dp"] {
		t.Fatalf("选中后下拉框应收起")
	}

	// 浮层单独一帧：弹窗遮罩会吃掉整屏点击，不能和可交互控件放在同一帧验证。
	frame(c, func() {
		ok, cancel := c.Modal("md", ui.Rect(0, 0, 960, 720), "删除确认", "删除后不可恢复，是否继续？", "删除", "取消")
		modalOK = ok
		closeAlert = closeAlert || cancel
		inner, closed := c.Drawer("dr", ui.Rect(0, 0, 960, 720), 360, "编辑资料", "改动会在保存后生效")
		drawerClosed = inner.W > 0 && !closed
	})
	if !drawerClosed {
		t.Fatalf("抽屉内容区异常")
	}
	if modalOK || closeAlert {
		t.Fatalf("无点击不应返回确定/取消")
	}
}

// TestExtraWidgetsColors 深色 / 浅色两套配色都能画（不 panic）。
func TestExtraWidgetsColors(t *testing.T) {
	for _, pal := range []Palette{Dark(), Light()} {
		s := ui.NewSurface("softui-extra", ui.SurfaceOptions{W: 480, H: 360, Scale: 1, BG: pal.BG})
		c := New(s, pal)
		v := float32(0.5)
		sel := "a"
		frame(c, func() {
			c.Alert("a1", ui.Rect(16, 16, 440, 50), "", "浅色主题下的提示条", AlertWarn)
			c.ProgressRing(80, 140, 36, 7, v, pal.Accent2)
			c.SkeletonBlock(ui.Rect(160, 110, 260, 70))
			c.Empty(ui.Rect(16, 200, 440, 120), "✦", "空状态", "换个关键词再试试")
		})
		_ = sel
	}
}
