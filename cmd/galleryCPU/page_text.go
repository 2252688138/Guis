// guis — galleryCPU：文本与富文本页（对标 cmd/gallery 的 text）
// Markdown 渲染 / 富文本 / 代码高亮。

package main

import (
	"strings"

	"github.com/2252688138/Guis/ui"
)

// pageText 第 8 页：文本与富文本。
func (a *app) pageText(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("文本与富文本", "Markdown 渲染 / 富文本 / 代码高亮 —— 排版也是 CPU 逐行放置在 Surface 上")

	// ---- Markdown ----
	cols := g.cols(2, 330)
	in := cx.Card(cols[0], "Markdown 渲染", "标题 / 列表 / 引用 / 行内代码 / 代码块")
	a.markdown(p, in, []string{
		"# 一级标题",
		"## 二级标题",
		"",
		"普通段落文本，支持 **粗体** 与 `行内代码` 混排，",
		"超长句子自动换行到下一行继续绘制。",
		"",
		"- 无序列表项一",
		"- 无序列表项二",
		"  1. 嵌套有序项",
		"  2. 嵌套有序项",
		"",
		"> 引用：静态内容、零重绘。",
		"",
		"```go",
		"func main() { println(\"hi\") }",
		"```",
	})

	// ---- 富文本 ----
	in = cx.Card(cols[1], "富文本", "多字号 / 多颜色 / 行内高亮块")
	a.richText(p, in)

	// ---- 代码高亮 ----
	row := g.row(300)
	in = cx.Card(row, "代码高亮", "关键字 / 字符串 / 注释 / 数字四类着色，行号对齐")
	a.codeLines(p, ui.Rect(in.X, in.Y, in.W, 232), []codeLine{
		{8, "// galleryCPU: 页面全部由 CPU 绘制", cComment},
		{8, "package main", cKey},
		{0, "", cText},
		{8, "import", cKey2},
		{2, "\"github.com/2252688138/Guis/ui\"", cStr},
		{8, ")", cKey2},
		{0, "", cText},
		{8, "func", cKey2},
		{1, " main() {", cText},
		{2, "cx := softui.New(surf)", cIdent},
		{2, "cx.BeginFrame(1.0 / 30)", cIdent},
		{2, "cx.Button(\"ok\", r, \"确定\", softui.Primary)", cIdent},
		{2, "cx.EndFrame()", cIdent},
		{1, "}", cText},
	}, 0)

	g.end()
}

// markdown 简易 Markdown 渲染（标题 / 列表 / 引用 / 代码块 / 粗体与行内代码）。
func (a *app) markdown(p pal, r ui.RectF, lines []string) {
	s := a.surf
	y := r.Y
	inCode := false
	for _, ln := range lines {
		switch {
		case strings.HasPrefix(ln, "```"):
			inCode = !inCode
			y += 4
			continue
		case inCode:
			s.FillRect(ui.Rect(r.X-4, y-2, r.W+8, 19), fx(p.bg, 0.55))
			a.txt(r.X+4, y, ln, 11, 400, p.ok)
			y += 18
			continue
		case strings.HasPrefix(ln, "# "):
			a.txt(r.X, y, strings.TrimPrefix(ln, "# "), 15.5, 700, p.ink)
			y += 24
			s.FillRect(ui.Rect(r.X, y-6, r.W, 1), fx(p.border, 0.8))
		case strings.HasPrefix(ln, "## "):
			a.txt(r.X, y, strings.TrimPrefix(ln, "## "), 13.5, 700, p.ink)
			y += 22
		case strings.HasPrefix(ln, "> "):
			s.FillRoundRect(ui.Rect(r.X, y, 3, 16), 1.5, p.accent)
			a.txt(r.X+10, y, strings.TrimPrefix(ln, "> "), 11.5, 400, p.inkSub)
			y += 21
		case strings.HasPrefix(ln, "- "):
			s.FillCircle(r.X+4, y+7, 2.4, p.accent)
			a.txt(r.X+13, y, strings.TrimPrefix(ln, "- "), 11.5, 400, p.inkSub)
			y += 19
		case strings.HasPrefix(ln, "  "):
			a.txt(r.X+26, y, strings.TrimSpace(ln), 11, 400, p.muted)
			y += 17
		case ln == "":
			y += 8
		default:
			y += a.richLine(p, r.X, y, ln, r.W, 11.5, 19)
		}
		if y > r.Y+r.H+10 {
			return
		}
	}
}

// richLine 画一行带 **粗体** 与 `行内代码` 的文本，返回行高（自动换行）。
func (a *app) richLine(p pal, x, y float32, text string, maxW float32, size, lineH float32) float32 {
	s := a.surf
	cx, cy := x, y
	i := 0
	rs := []rune(text)
	flush := func(word string, bold bool, code bool) {
		if word == "" {
			return
		}
		w, _ := a.measure(word, size, boolW(bold))
		if cx+w > x+maxW {
			cx = x
			cy += lineH
		}
		wt := int32(400)
		if bold {
			wt = 600
		}
		col := p.inkSub
		if code {
			s.FillRoundRect(ui.Rect(cx-3, cy-1, w+6, size+5), 4, fx(p.accent, 0.14))
			col = p.accent
		} else if bold {
			col = p.ink
		}
		s.Text(cx, cy, word, ui.SurfaceTextStyle{Color: col, Font: font(size, wt)})
		cx += w
	}
	for i < len(rs) {
		if i+1 < len(rs) && rs[i] == '*' && rs[i+1] == '*' {
			j := i + 2
			for j+1 < len(rs) && !(rs[j] == '*' && rs[j+1] == '*') {
				j++
			}
			flush(string(rs[i+2:j]), true, false)
			i = j + 2
			continue
		}
		if rs[i] == '`' {
			j := i + 1
			for j < len(rs) && rs[j] != '`' {
				j++
			}
			flush(string(rs[i+1:j]), false, true)
			i = j + 1
			continue
		}
		j := i
		for j < len(rs) && rs[j] != '*' && rs[j] != '`' {
			j++
		}
		flush(string(rs[i:j]), false, false)
		i = j
	}
	return cy - y + lineH
}

// boolW 粗体取 600，普通 400。
func boolW(bold bool) int32 {
	if bold {
		return 600
	}
	return 400
}

// richText 富文本示例：多字号 + 行内高亮 + 分栏。
func (a *app) richText(p pal, r ui.RectF) {
	s := a.surf
	s.FillRoundRect(ui.Rect(r.X, r.Y, r.W, 26), 8, fx(p.accent, 0.14))
	a.txt(r.X+10, r.Y+5, "富文本标题：同一行内混排不同字号与颜色", 13.5, 700, p.ink)
	y := r.Y + 40
	a.richLine(p, r.X, y, "正文段落：支持 **加粗强调**、`内联代码` 与普通文本混排，超出宽度自动折行，行高固定避免抖动。", r.W, 11.5, 20)
	y += 46
	a.txt(r.X, y, "字号阶梯", 11, 600, p.muted)
	y += 20
	for _, sz := range []float32{17, 15, 13, 11.5, 10} {
		a.txt(r.X, y, "字号 "+fmtInt(int(sz+0.5))+" px — Surface.Text 逐行光栅", sz, 400, p.inkSub)
		y += sz + 8
	}
	y += 6
	a.txt(r.X, y, "行内高亮块", 11, 600, p.muted)
	y += 20
	for i, tag := range []string{"TODO", "FIXME", "NOTE"} {
		x := r.X + float32(i)*86
		s.FillRoundRect(ui.Rect(x, y, 78, 22), 6, fx([]string{p.warn, p.danger, p.ok}[i], 0.16))
		a.textMid(ui.Rect(x, y, 78, 22), tag, 10.5, 600, []string{p.warn, p.danger, p.ok}[i])
	}
}

// 代码高亮的四类颜色槽。
const (
	cText = iota
	cKey
	cKey2
	cStr
	cComment
	cIdent
)

// codeLine 一行代码：缩进层级 + 文本 + 着色槽。
//
// 注意：字段顺序与字面量保持一致 `{缩进, 文本, 颜色}`，缩进以 4 空格为单位。
type codeLine struct {
	Indent int
	Text   string
	Color  int
}

// codeLines 代码块：行号列 + 语法着色 + 可选小地图。
func (a *app) codeLines(p pal, r ui.RectF, lines []codeLine, miniMapW float32) {
	s := a.surf
	s.FillRoundRect(r, 10, fx(p.bg, 0.72))
	s.StrokeRoundRect(r, 10, 1, p.border)
	s.FillRect(ui.Rect(r.X+34, r.Y+8, 1, r.H-16), fx(p.border, 0.8))
	lineH := float32(17)
	col := func(kind int) string {
		switch kind {
		case cKey:
			return p.accent2
		case cKey2:
			return p.accent
		case cStr:
			return p.ok
		case cComment:
			return p.muted
		case cIdent:
			return p.ink
		}
		return p.inkSub
	}
	mapW := float32(0)
	if miniMapW > 0 {
		mapW = miniMapW
		s.FillRect(ui.Rect(r.X+r.W-mapW-6, r.Y+8, 1, r.H-16), fx(p.border, 0.8))
	}
	y := r.Y + 8
	for i, ln := range lines {
		if y+lineH > r.Y+r.H-6 {
			break
		}
		a.txtRight(ui.Rect(r.X+2, y, 26, lineH), fmtInt(i+1), 10, 400, p.muted)
		txt := strings.Repeat("    ", ln.Indent) + ln.Text
		a.txt(r.X+42, y, txt, 11, 400, col(ln.Color))
		if mapW > 0 {
			w, _ := a.measure(txt, 4, 400)
			if w > mapW-6 {
				w = mapW - 6
			}
			s.FillRect(ui.Rect(r.X+r.W-mapW, y+2, w, 3), fx(col(ln.Color), 0.55))
		}
		y += lineH
	}
}
