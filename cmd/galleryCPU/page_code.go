// guis — galleryCPU：代码编辑器页（对标 cmd/gallery 的 code）
// 行号 + 语法高亮 + 小地图 + 状态栏 + 右键菜单。

package main

import (
	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 代码页状态。
var (
	cLang   int
	cFont   float32 = 12
	cMenu           = -1
	cQuery  string
	cStatus = "就绪"
	cWrap   bool
	cEd     = &softui.CodeState{Title: "main.go", Lang: "Go", Font: 12, SelLine: -1}
)

// cSample 编辑器演示内容。
var cSample = []codeLine{
	{0, "// galleryCPU: 一个页面 = 一个函数，坐标从视口算起", cComment},
	{0, "package main", cKey},
	{0, "", cText},
	{0, "import (", cKey2},
	{1, "\"github.com/2252688138/Guis/ui\"", cStr},
	{1, "\"github.com/2252688138/Guis/ui/softui\"", cStr},
	{0, ")", cKey2},
	{0, "", cText},
	{0, "func (a *app) pageCode(p pal, c ui.RectF) {", cKey2},
	{1, "cx := a.softFrame(p)", cIdent},
	{1, "defer cx.EndFrame()", cIdent},
	{1, "g := a.newPG(p, c)", cIdent},
	{1, "g.head(\"代码编辑器\", \"虚拟渲染 / 语法高亮\")", cIdent},
	{1, "", cText},
	{1, "// 只画可视区的行：10 万行也不卡", cComment},
	{1, "for i := first; i < last; i++ {", cKey2},
	{2, "a.txt(x, y, lines[i], 12, 400, p.ink)", cIdent},
	{2, "y += lineH", cIdent},
	{1, "}", cText},
	{0, "}", cText},
}

// softCode 把页面的着色槽（cKey / cStr…）映射成 softui 编辑器的 token 槽：
// 两边的语义一一对应（关键字 / 类型 / 字符串 / 注释 / 标识符）。
func softCode(src []codeLine) []softui.CodeLine {
	out := make([]softui.CodeLine, len(src))
	for i, ln := range src {
		out[i] = softui.CodeLine{Indent: ln.Indent, Text: ln.Text, Kind: codeKindOf(ln.Color)}
	}
	return out
}

func codeKindOf(k int) softui.CodeKind {
	switch k {
	case cKey:
		return softui.CodeFunc
	case cKey2:
		return softui.CodeType
	case cStr:
		return softui.CodeString
	case cComment:
		return softui.CodeComment
	}
	return softui.CodeText
}

// codeStyleOf 编辑器配色跟随当前深浅色主题（与 GPU 版 DarkCodeTheme 同色）。
func codeStyleOf(dark bool) *softui.CodeStyle {
	if dark {
		s := softui.DarkCodeStyle()
		return &s
	}
	s := softui.LightCodeStyle()
	return &s
}

// pageCode 第 12 页：代码编辑器。
func (a *app) pageCode(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("代码编辑器", "十万行虚拟渲染 / 语法高亮 / 行号 + 小地图 / 右键菜单")

	// ---- 工具栏 ----
	row := g.row(126)
	in := cx.Card(row, "编辑器选项", "语言 / 字号 / 搜索 / 换行")
	cx.Dropdown("c.lang", ui.Rect(in.X, in.Y, 160, 52), "语言", []string{"Go", "Rust", "TypeScript", "Python"}, &cLang)
	cx.TextIn(ui.Rect(in.X+180, in.Y+4, 40, 18), "字号", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Stepper("c.font", ui.Rect(in.X+224, in.Y+2, 120, 30), &cFont, 9, 20, 1, "px")
	cx.Search("c.search", ui.Rect(in.X+360, in.Y+1, minF(220, in.W-370), 32), &cQuery, "搜索代码…")
	cx.SwitchRow("c.wrap", "自动换行", "超长行折行显示", ui.Rect(in.X+in.W-220, in.Y+2, 210, 34), &cWrap)

	// ---- 编辑器 ----
	// 交给 softui 的 CPU 代码编辑器组件：行号槽 / 当前行 / 语法着色 / 小地图 /
	// 滚动条 / 光标闪烁 / 直接输入都在组件里，页面只负责布局与状态栏。
	row = g.row(360)
	in = cx.Card(row, "main.go", "行号 + 着色 + 右侧小地图；滚轮 / 方向键 / 直接输入都能用")
	if cEd.Lines == nil {
		cEd.Lines = softCode(cSample)
	}
	cEd.Font = cFont
	cEd.Lang = []string{"Go", "Rust", "TypeScript", "Python"}[clampI(cLang, 0, 3)]
	cEd.Style = codeStyleOf(a.dark)
	if cx.CodeEditor("c.edit", ui.Rect(in.X, in.Y, in.W, 250), cEd, nil) {
		cStatus = "已修改 · 行 " + fmtInt(cEd.Line+1)
	}

	// 状态栏
	sy := in.Y + 258
	cx.S.FillRoundRect(ui.Rect(in.X, sy, in.W, 24), 6, fx(p.bg, 0.6))
	cx.TextIn(ui.Rect(in.X+8, sy, 300, 24), cStatus, 10.5, 400, p.muted, ui.SurfaceAlignLeft)
	cx.TextIn(ui.Rect(in.X+in.W-330, sy, 322, 24),
		"行 "+fmtInt(cEd.Line+1)+"　列 "+fmtInt(cEd.Col+1)+"　UTF-8　"+cEd.Lang, 10.5, 400, p.muted, ui.SurfaceAlignRight)

	// ---- 右键菜单 ----
	cols := g.cols(2, 150)
	in = cx.Card(cols[0], "右键菜单", "点按钮模拟右键：菜单项在浮层绘制，选完自动收起")
	if cx.Button("c.ctx", ui.Rect(in.X, in.Y+4, 120, 32), "打开菜单", softui.Secondary) {
		cMenu = 0
	}
	cx.TextIn(ui.Rect(in.X+132, in.Y+10, in.W-140, 18), "菜单项：剪切 / 复制 / 粘贴 / 格式化", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Kbd(ui.Rect(in.X, in.Y+50, in.W, 22), []string{"Ctrl", "Z", "Ctrl", "Shift", "F"})

	in = cx.Card(cols[1], "性能提示", "只重绘可视区，静止时不产生帧")
	cx.KV(ui.Rect(in.X, in.Y, in.W, 104), [][2]string{
		{"渲染方式", "可视区行"},
		{"行高", "17 px"},
		{"小地图", "4 px 缩影"},
		{"重绘", "仅在滚动 / 输入时"},
	})

	g.end()

	// ---- 浮层菜单 ----
	if cMenu >= 0 {
		mr := ui.Rect(c.X+c.W/2-90, c.Y+c.H/2-70, 180, 132)
		idx := cx.Menu("c.menu", mr, []string{"剪切", "复制", "粘贴", "-", "格式化文档", "保存"})
		if idx >= 0 {
			cStatus = "已执行：" + []string{"剪切", "复制", "粘贴", "-", "格式化文档", "保存"}[idx]
			a.toast, a.toastT = cStatus, 1.4
			cMenu = -1
		} else if mx, my, ok := a.mouse(); ok && a.clickT > 0.05 && !insideRect(mr, mx, my) {
			cMenu = -1
		}
	}
}
