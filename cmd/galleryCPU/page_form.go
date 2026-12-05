// guis — galleryCPU：表单与弹窗页（对标 cmd/gallery 的 form）
// 基础表单 / 高级输入 / 四类弹窗 / 抽屉。

package main

import (
	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 表单页跨帧状态。
var (
	fName, fMail, fNote   string
	fDept, fLevel, fColor int
	fAgree                bool
	fStep                 int
	fRate                 float32 = 3
	fModal                int     // 0 无 / 1 信息 / 2 确认 / 3 危险 / 4 表单
	fDrawer               bool
	fDone                 bool
)

// pageForm 第 2 页：表单与弹窗。
func (a *app) pageForm(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("表单与弹窗", "表单校验 / 下拉 / 日期 / 上传 / 四类弹窗 / 抽屉 —— 校验与焦点都由 CPU 组件库维护")

	// ---- 基础表单 ----
	cols := g.cols(3, 300)
	in := cx.Card(cols[0], "账号信息", "必填校验：失焦后显示错误提示")
	cx.TextBox("f.name", ui.Rect(in.X, in.Y, in.W, 52), "姓名", &fName, "请输入姓名")
	cx.TextBox("f.mail", ui.Rect(in.X, in.Y+62, in.W, 52), "邮箱", &fMail, "name@example.com")
	cx.TextBox("f.note", ui.Rect(in.X, in.Y+124, in.W, 52), "密码", &fNote, "至少 8 位")
	if fName == "" {
		cx.TextIn(ui.Rect(in.X, in.Y+180, in.W, 16), "✕ 姓名不能为空", 11, 400, p.danger, ui.SurfaceAlignLeft)
	} else {
		cx.TextIn(ui.Rect(in.X, in.Y+180, in.W, 16), "✓ 校验通过", 11, 400, p.ok, ui.SurfaceAlignLeft)
	}
	cx.Checkbox("f.agree", "同意服务条款", in.X, in.Y+204, &fAgree)

	in = cx.Card(cols[1], "归属与优先级", "下拉 / 日期 / 步进 / 评分")
	cx.Dropdown("f.dept", ui.Rect(in.X, in.Y, in.W, 52), "部门", []string{"研发部", "设计部", "运营部"}, &fDept)
	cx.Dropdown("f.level", ui.Rect(in.X, in.Y+62, in.W, 52), "优先级", []string{"低", "中", "高", "紧急"}, &fLevel)
	cx.TextIn(ui.Rect(in.X, in.Y+124, in.W, 16), "截止日期", 11, 400, p.muted, ui.SurfaceAlignLeft)
	day := ui.Rect(in.X, in.Y+142, in.W, 32)
	cx.S.Text(day.X+11, day.Y+8, "2026-12-05", ui.SurfaceTextStyle{Color: p.ink})
	cx.S.FillRoundRect(day, 8, p.card)
	cx.S.StrokeRoundRect(day, 8, 1, p.border)
	cx.S.Text(day.X+11, day.Y+8, "2026-12-05", ui.SurfaceTextStyle{Color: p.ink})
	cx.S.Text(day.X+day.W-24, day.Y+8, "▾", ui.SurfaceTextStyle{Color: p.muted})
	cx.TextIn(ui.Rect(in.X, in.Y+186, in.W, 16), "重要程度", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Rating("f.rate", in.X, in.Y+204, &fRate, 5)

	in = cx.Card(cols[2], "附件与进度", "拖放区 / 步骤条 / 提交按钮")
	cx.Uploader("f.up", ui.Rect(in.X, in.Y, in.W, 82), "拖入文件或点击选择")
	cx.Steps("f.steps", ui.Rect(in.X, in.Y+92, in.W, 46), []string{"填表", "校验", "提交"}, fStep)
	bw := float32(104)
	if cx.Button("f.submit", ui.Rect(in.X, in.Y+150, bw, 34), "提交表单", softui.Primary) {
		if fName == "" {
			a.toast, a.toastT = "提交失败：姓名不能为空", 1.8
		} else {
			fStep = 2
			a.toast, a.toastT = "提交成功", 1.6
		}
	}
	cx.Button("f.reset", ui.Rect(in.X+bw+10, in.Y+150, bw, 34), "重置", softui.Secondary)

	// ---- 高级输入 ----
	cols = g.cols(2, 176)
	in = cx.Card(cols[0], "搜索与步进", "搜索框（可清空）/ 数值步进器 / 颜色色板")
	cx.Search("f.search", ui.Rect(in.X, in.Y, in.W, 32), &fName, "搜索成员…")
	cx.Stepper("f.step", ui.Rect(in.X, in.Y+44, 160, 32), &fRate, 0, 5, 1, "星")
	cx.ColorSwatches("f.color", ui.Rect(in.X+180, in.Y+46, in.W-180, 28), []string{"#4c8dff", "#28c76f", "#ffab2e", "#ff5f5f"}, &fColor)
	cx.TextIn(ui.Rect(in.X, in.Y+96, in.W, 16), "快捷按键", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Kbd(ui.Rect(in.X, in.Y+116, in.W, 22), []string{"Ctrl", "S", "保存"})

	in = cx.Card(cols[1], "多行描述", "多行输入 + 字符计数")
	cx.TextArea("f.desc", ui.Rect(in.X, in.Y, in.W, 96), &fNote, "补充说明…")
	cnt := len([]rune(fNote))
	cx.TextIn(ui.Rect(in.X, in.Y+102, in.W, 16), fmtInt(cnt)+" / 200", 11, 400, p.muted, ui.SurfaceAlignRight)
	cx.Alert("f.hint", ui.Rect(in.X, in.Y+124, in.W, 40), "", "提交前请确认附件已上传完成", softui.AlertInfo)

	// ---- 四类弹窗与抽屉 ----
	row := g.row(120)
	in = cx.Card(row, "四类弹窗与抽屉", "信息 / 确认 / 危险 / 表单，以及右侧抽屉；遮罩会吃掉底层点击")
	bx := in.X
	for i, it := range []struct {
		id, label string
		kind      softui.ButtonKind
	}{
		{"m.info", "信息弹窗", softui.Secondary},
		{"m.confirm", "确认弹窗", softui.Primary},
		{"m.danger", "危险弹窗", softui.Danger},
		{"m.form", "表单弹窗", softui.Ghost},
		{"m.drawer", "右侧抽屉", softui.Secondary},
	} {
		if cx.Button(it.id, ui.Rect(bx, in.Y+6, 100, 34), it.label, it.kind) {
			switch i {
			case 4:
				fDrawer = true
			default:
				fModal = i + 1
			}
		}
		bx += 110
	}
	cx.TextIn(ui.Rect(in.X, in.Y+52, in.W, 18), "弹窗画在页面内容之后：命中区倒查，最后登记的即最上层，底层控件收不到这次点击。", 11.5, 400, p.muted, ui.SurfaceAlignLeft)

	g.end()

	// ---- 浮层（最后绘制） ----
	if fDrawer {
		inner, closed := cx.Drawer("f.drawer", c, 360, "编辑资料", "改动会在保存后生效")
		cx.TextBox("d.name", ui.Rect(inner.X, inner.Y, inner.W, 52), "昵称", &fName, "请输入昵称")
		cx.Dropdown("d.dept", ui.Rect(inner.X, inner.Y+64, inner.W, 52), "部门", []string{"研发部", "设计部", "运营部"}, &fDept)
		cx.TextArea("d.note", ui.Rect(inner.X, inner.Y+130, inner.W, 96), &fNote, "备注…")
		if cx.Button("d.save", ui.Rect(inner.X, inner.Y+240, 96, 34), "保存", softui.Primary) {
			fDrawer = false
		}
		if cx.Button("d.cancel", ui.Rect(inner.X+106, inner.Y+240, 96, 34), "取消", softui.Secondary) || closed {
			fDrawer = false
		}
	}
	if fModal > 0 {
		title, text, okLabel := "提示", "这是一条信息提示。", "知道了"
		switch fModal {
		case 2:
			title, text, okLabel = "确认操作", "确定要发布这份配置吗？", "确定"
		case 3:
			title, text, okLabel = "危险操作", "删除后不可恢复，是否继续？", "删除"
		case 4:
			title, text, okLabel = "新建成员", "填写成员信息后邀请加入。", "创建"
		}
		ok, cancel := cx.Modal("f.modal", c, title, text, okLabel, "取消")
		if ok {
			fDone = true
			a.toast, a.toastT = "已确认："+title, 1.6
			fModal = 0
		}
		if cancel {
			fModal = 0
		}
	}
	_ = fDone
}

// fmtInt 整数转字符串（避免页面文件额外引入 fmt）。
func fmtInt(v int) string {
	if v == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
