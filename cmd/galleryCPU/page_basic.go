// guis — galleryCPU：基础组件页（对标 cmd/gallery 的 basic）
// 按钮 / 分段 / 输入 / 下拉 / 多行输入 / 开关 / 复选 / 单选 / 滑块 /
// 导航 / 提示 / 标签 / 头像 / 进度 / 数据展示。

package main

import (
	"fmt"

	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 基础组件页的跨帧状态（包级，与 cmd/gallery 的写法一致）。
var (
	bSeg, bDrop, bRadio, bNav  int
	bAuto, bSync, bChkA, bChkB bool
	bName, bSearch, bNote      string
	bVol                       float32 = 0.45
	bTagOpen                           = true
)

// pageBasic 第 1 页：基础组件总览。
func (a *app) pageBasic(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("基础组件", "按钮 / 输入 / 下拉框 / 多行输入 / 滑块 / 开关 / 导航 / 提示 —— 每个控件都是 ui.Surface 逐像素画出来的")

	// ---- 按钮与分段 ----
	row := g.row(184)
	in := cx.Card(row, "按钮与分段", "四类按钮：主要 / 次要 / 幽灵 / 危险；悬停提亮、按下位移")
	by := in.Y + 2
	if cx.Button("b.primary", ui.Rect(in.X, by, 108, 34), "保存更改", softui.Primary) {
		a.toast, a.toastT = "已保存（CPU 绘制）", 1.6
	}
	cx.Button("b.second", ui.Rect(in.X+118, by, 100, 34), "次要操作", softui.Secondary)
	cx.Button("b.ghost", ui.Rect(in.X+228, by, 100, 34), "幽灵按钮", softui.Ghost)
	if cx.Button("b.danger", ui.Rect(in.X+338, by, 100, 34), "删除", softui.Danger) {
		a.toast, a.toastT = "危险操作已取消", 1.6
	}
	if in.W > 520 {
		cx.TextIn(ui.Rect(in.X+456, by, in.W-456, 34), "← 点击任意按钮看反馈", 11.5, 400, p.muted, ui.SurfaceAlignLeft)
	}

	// 尺寸档 + 分段控件
	sy := by + 52
	cx.TextIn(ui.Rect(in.X, sy, 60, 24), "尺寸", 11.5, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Button("b.sm", ui.Rect(in.X+50, sy+2, 64, 26), "小", softui.Secondary)
	cx.Button("b.md", ui.Rect(in.X+122, sy, 74, 30), "中", softui.Secondary)
	cx.Button("b.lg", ui.Rect(in.X+204, sy-3, 86, 36), "大", softui.Secondary)
	segW := minF(in.W-in.X*0-430, 300)
	if segW < 200 {
		segW = 200
	}
	cx.Segmented("b.seg", ui.Rect(in.X+320, sy-2, segW, 34), []string{"概览", "明细", "设置"}, &bSeg)

	// ---- 输入类 ----
	cols := g.cols(2, 212)
	in = cx.Card(cols[0], "输入类", "单行 / 搜索 / 下拉：聚焦高亮、光标闪烁、展开态由框架维护")
	cx.TextBox("b.name", ui.Rect(in.X, in.Y, in.W, 52), "用户名", &bName, "请输入用户名")
	cx.Search("b.search", ui.Rect(in.X, in.Y+64, in.W, 32), &bSearch, "搜索组件…")
	cx.Dropdown("b.drop", ui.Rect(in.X, in.Y+108, in.W, 52), "展示密度", []string{"紧凑", "标准", "宽松"}, &bDrop)

	in = cx.Card(cols[1], "多行输入", "回车换行、超出高度按光标自动滚动")
	cx.TextArea("b.note", ui.Rect(in.X, in.Y, in.W, 118), &bNote, "写点什么…（支持多行）")
	cx.Kbd(ui.Rect(in.X, in.Y+128, in.W, 22), []string{"Ctrl", "Enter"})

	// ---- 开关与选择 ----
	cols = g.cols(2, 178)
	in = cx.Card(cols[0], "开关与复选", "开关行 / 复选框：状态放在业务变量里")
	cx.SwitchRow("b.auto", "自动保存", "每隔 30 秒落盘一次", ui.Rect(in.X, in.Y, in.W, 46), &bAuto)
	cx.SwitchRow("b.sync", "云端同步", "跟随系统主题", ui.Rect(in.X, in.Y+52, in.W, 46), &bSync)
	cx.Checkbox("b.chk1", "记住密码", in.X, in.Y+108, &bChkA)
	cx.Checkbox("b.chk2", "开机自启", in.X+120, in.Y+108, &bChkB)

	in = cx.Card(cols[1], "单选与滑块", "单选组 + 滑块（拖动时整条轨道跟随）")
	cx.Radio("b.r1", "深色主题", in.X, in.Y+2, &bRadio, 0)
	cx.Radio("b.r2", "浅色主题", in.X, in.Y+30, &bRadio, 1)
	cx.Radio("b.r3", "跟随系统", in.X, in.Y+58, &bRadio, 2)
	cx.TextIn(ui.Rect(in.X, in.Y+90, in.W, 18), fmt.Sprintf("音量 %.0f%%", bVol*100), 11.5, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Slider("b.vol", ui.Rect(in.X, in.Y+112, in.W, 24), &bVol, 0, 1)

	// ---- 导航与提示 ----
	cols = g.cols(2, 200)
	in = cx.Card(cols[0], "导航列表", "图标 + 标题 + 说明，选中态跟随主题")
	cx.NavList("b.nav", ui.Rect(in.X, in.Y, in.W, 138), []softui.NavItem{
		{Glyph: "◈", Label: "基础组件", Desc: "按钮 / 输入 / 开关"},
		{Glyph: "▦", Label: "表单弹窗", Desc: "校验 / 上传 / 抽屉"},
		{Glyph: "▤", Label: "列表表格", Desc: "树 / 卡片 / 分页"},
	}, &bNav)

	in = cx.Card(cols[1], "提示与标签", "四类提示条 + 徽章 / 标签 / 头像 / 加载圈")
	cx.Alert("b.alert", ui.Rect(in.X, in.Y, in.W, 50), "保存成功", "配置已写入本地文件（CPU 绘制）", softui.AlertOK)
	ay := in.Y + 60
	aw := cx.Badge(in.X+6, ay, "NEW", p.accent)
	cx.Badge(in.X+aw+16, ay, "12", p.danger)
	cx.Avatar(in.X+6+30, ay+38, 15, "S", p.accent2)
	cx.Avatar(in.X+42+30, ay+38, 15, "K", p.ok)
	tw, _, _ := cx.Tag("b.tag", "标签", in.X+110, ay+30, bTagOpen)
	_ = tw
	cx.Progress(ui.Rect(in.X+110, ay+58, in.W-120, 6), 0.62, p.accent, true)
	cx.Spinner(ui.Rect(in.X+in.W-30, ay+52, 18, 18), p.accent2)

	// ---- 数据展示 ----
	cols = g.cols(3, 108)
	cx.Stat(cols[0], "今日请求", "12,480", "+8.2%", true)
	cx.Stat(cols[1], "平均耗时", "38 ms", "-4.1%", true)
	cx.Stat(cols[2], "错误率", "0.42%", "+0.03%", false)

	row = g.row(126)
	in = cx.Card(row, "键值明细", "KV 行：标签左对齐、值右对齐，隔行分隔线")
	cx.KV(ui.Rect(in.X, in.Y, minF(in.W, 420), 100), [][2]string{
		{"运行时", "Windows / WGL"},
		{"绘制方式", "ui.Surface 逐像素"},
		{"控件来源", "ui/softui"},
	})

	g.end()
}
