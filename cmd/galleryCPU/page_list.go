// guis — galleryCPU：列表与表格页（对标 cmd/gallery 的 list）
// 页签切换：文件树 / 图文卡片 / 列表 / 社区帖子 / 分页，数据表格 / 聊天 / 虚拟列表。

package main

import (
	"fmt"

	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 列表页跨帧状态。
var (
	lTab, lPage, lRow int
	lTreeSel          string = "main"
	lTree                    = map[string]bool{"src": true, "ui": false}
	lList             int
)

// lNodes 文件树数据。
var lNodes = []softui.TreeNode{
	{Key: "src", Label: "src", Children: []softui.TreeNode{
		{Key: "main", Label: "main.go"},
		{Key: "ui", Label: "ui", Children: []softui.TreeNode{
			{Key: "button", Label: "button.go"},
			{Key: "table", Label: "table.go"},
		}},
	}},
	{Key: "doc", Label: "docs", Children: []softui.TreeNode{
		{Key: "readme", Label: "README.md"},
	}},
}

// lRows 表格演示数据。
var lRows = [][]string{
	{"任务 001", "渲染", "进行中", "62%"},
	{"任务 002", "构建", "已完成", "100%"},
	{"任务 003", "测试", "排队中", "0%"},
	{"任务 004", "部署", "失败", "38%"},
	{"任务 005", "回滚", "已完成", "100%"},
}

// pageList 第 3 页：列表与表格。
func (a *app) pageList(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("列表与表格", "文件树 / 图文卡片 / 列表 / 社区帖子 / 分页 / 数据表格 —— 点页签切换")

	row := g.row(40)
	cx.Tabs("l.tabs", ui.Rect(row.X, row.Y, minF(row.W, 300), 34), []string{"列表", "表格"}, &lTab)

	if lTab == 0 {
		// ---- 文件树 + 图文卡片 ----
		cols := g.cols(2, 240)
		in := cx.Card(cols[0], "文件树", "首列缩进 + 展开箭头，父行折叠整棵子树")
		cx.Tree("l.tree", ui.Rect(in.X, in.Y, in.W, 168), lNodes, &lTreeSel, lTree)

		in = cx.Card(cols[1], "图文卡片", "封面占位 + 标题 + 描述 + 标签")
		cw := (in.W - 10) / 2
		for i := 0; i < 2; i++ {
			r := ui.Rect(in.X+float32(i)*(cw+10), in.Y, cw, 148)
			cx.S.FillRoundRect(r, 10, p.card)
			cx.S.FillRect(ui.Rect(r.X, r.Y, r.W, 66), fx(p.accent, 0.22+0.12*float32(i)))
			cx.TextMid(ui.Rect(r.X, r.Y, r.W, 66), []string{"◈", "✦"}[i], 22, 400, p.accent)
			cx.TextIn(ui.Rect(r.X+10, r.Y+74, r.W-20, 18), []string{"设计规范 v2", "组件速查表"}[i], 12, 600, p.ink, ui.SurfaceAlignLeft)
			cx.TextIn(ui.Rect(r.X+10, r.Y+96, r.W-20, 32), "CPU 绘制的封面与文字，支持悬停反馈", 10.5, 400, p.muted, ui.SurfaceAlignLeft)
			cx.TextIn(ui.Rect(r.X+10, r.Y+126, r.W-20, 16), "更新于 12-04", 10, 400, p.muted, ui.SurfaceAlignLeft)
		}

		// ---- 列表 + 社区帖子 ----
		cols = g.cols(2, 200)
		in = cx.Card(cols[0], "列表", "单选列表，选中态跟随主题")
		cx.List("l.list", ui.Rect(in.X, in.Y, in.W, 120), []string{"收件箱（3）", "已发送", "星标", "回收站"}, &lList)

		in = cx.Card(cols[1], "社区帖子", "头像 + 昵称 + 正文 + 互动行")
		for i := 0; i < 2; i++ {
			y := in.Y + float32(i)*62
			cx.Avatar(in.X+14, y+14, 12, []string{"S", "K"}[i], []string{p.accent, p.ok}[i])
			cx.TextIn(ui.Rect(in.X+34, y+2, in.W-40, 16), []string{"树先生", "Kiko"}[i], 11.5, 600, p.ink, ui.SurfaceAlignLeft)
			cx.TextIn(ui.Rect(in.X+34, y+20, in.W-40, 16), "这个 CPU 组件库真不错，顺手就接进来了", 11, 400, p.inkSub, ui.SurfaceAlignLeft)
			cx.TextIn(ui.Rect(in.X+34, y+38, in.W-40, 16), "♥ 12   ↻ 3   ⋯", 10, 400, p.muted, ui.SurfaceAlignLeft)
		}

		// ---- 分页 ----
		row = g.row(56)
		cx.TextIn(ui.Rect(row.X, row.Y+6, 140, 20), "共 128 条记录", 11.5, 400, p.muted, ui.SurfaceAlignLeft)
		cx.Pagination("l.page", ui.Rect(row.X+row.W-350, row.Y+2, 350, 30), &lPage, 12)
	} else {
		// ---- 数据表格 ----
		row = g.row(240)
		in := cx.Card(row, "数据表格", "斑马纹行 + 状态标签 + 点击行选中")
		cols := []softui.Column{
			{Title: "任务", Width: 0},
			{Title: "类型"},
			{Title: "状态"},
			{Title: "进度", Align: ui.SurfaceAlignRight},
		}
		cx.Table("l.table", ui.Rect(in.X, in.Y, in.W, 168), cols, lRows, &lRow)

		// ---- 聊天 + 虚拟列表 ----
		cols2 := g.cols(2, 210)
		in = cx.Card(cols2[0], "聊天消息", "左右气泡 + 时间戳")
		msgs := []struct {
			me   bool
			text string
		}{
			{false, "这个页面也是 CPU 画的吗？"},
			{true, "是的，整窗只有一块 Surface"},
			{false, "那帧率怎么样？"},
			{true, "静止时零重绘，动起来 30fps 上限"},
		}
		y := in.Y + 2
		for _, m := range msgs {
			bw := in.W * 0.66
			if m.me {
				r := ui.Rect(in.X+in.W-bw, y, bw, 30)
				cx.S.FillRoundRect(r, 8, p.accent)
				cx.TextIn(ui.Rect(r.X+10, r.Y+6, r.W-20, 18), m.text, 11, 400, "#ffffff", ui.SurfaceAlignLeft)
			} else {
				r := ui.Rect(in.X, y, bw, 30)
				cx.S.FillRoundRect(r, 8, p.card)
				cx.TextIn(ui.Rect(r.X+10, r.Y+6, r.W-20, 18), m.text, 11, 400, p.ink, ui.SurfaceAlignLeft)
			}
			y += 38
		}

		in = cx.Card(cols2[1], "虚拟列表", "只渲染可视区内的行（10 万行也不卡）")
		for i := 0; i < 8; i++ {
			y := in.Y + float32(i)*20
			cx.S.FillRect(ui.Rect(in.X, y, in.W, 18), map[bool]string{true: p.card, false: "transparent"}[i%2 == 0])
			cx.TextIn(ui.Rect(in.X+6, y, in.W*0.6, 18), fmt.Sprintf("第 %d 行 · 虚拟渲染", i+1+int(a.scrollY)), 10.5, 400, p.inkSub, ui.SurfaceAlignLeft)
			cx.TextIn(ui.Rect(in.X+in.W*0.6, y, in.W*0.4-6, 18), fmt.Sprintf("%d B", 128*(i+1)), 10.5, 400, p.muted, ui.SurfaceAlignRight)
		}
	}

	g.end()
}
