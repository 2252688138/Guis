// guis — softui：CPU 自绘代码编辑器（对齐 GPU 版 ui.CodeEditor）
//
// 与 GPU 版一致的构成：行号槽（当前行高亮）/ 代码区（语法着色）/ 右侧小地图 /
// 叠加滚动条 / 光标闪烁 / 按行选区。区别只在绘制：这里全部由 ui.Surface 光栅。

package softui

import (
	"strings"

	"github.com/2252688138/Guis/ui"
)

// CodeKind 语法着色分类（与 GPU 版 CodeTheme 的 token 一一对应）。
type CodeKind int

const (
	// CodeText 普通标识符 / 空白。
	CodeText CodeKind = iota
	// CodeKeyword 关键字。
	CodeKeyword
	// CodeType 类型名。
	CodeType
	// CodeString 字符串。
	CodeString
	// CodeComment 注释。
	CodeComment
	// CodeNumber 数字。
	CodeNumber
	// CodeFunc 函数名。
	CodeFunc
	// CodeOp 运算符。
	CodeOp
	// CodePunct 标点。
	CodePunct
)

// CodeLine 一行代码：缩进层级 + 正文 + 着色分类。
type CodeLine struct {
	Indent int
	Text   string
	Kind   CodeKind
}

// CodeStyle 编辑器配色（默认与 ui.DarkCodeTheme 同色）。
type CodeStyle struct {
	Bg, GutterBg, GutterText, GutterActive string
	CurrentLine, Selection, Caret          string
	IndentGuide, Scrollbar                 string
	MinimapBg, MinimapView, MinimapLine    string
	Text, Border                           string
	Keyword, Type, String, Comment         string
	Number, Func, Op, Punct                string
}

// DarkCodeStyle 深色配色（与 ui.DarkCodeTheme 同色）。
func DarkCodeStyle() CodeStyle {
	return CodeStyle{
		Bg: "#0d1117", GutterBg: "#0b0f16", GutterText: "#4b5563", GutterActive: "#c9d1d9",
		CurrentLine: "rgba(110,130,180,0.10)", Selection: "rgba(58,110,196,0.42)", Caret: "#e6edf3",
		IndentGuide: "rgba(255,255,255,0.07)", Scrollbar: "rgba(255,255,255,0.18)",
		MinimapBg: "#0a0e14", MinimapView: "rgba(255,255,255,0.10)", MinimapLine: "rgba(160,180,210,0.55)",
		Text: "#c9d1d9", Border: "#243352",
		Keyword: "#ff7b72", Type: "#79c0ff", String: "#a5d6ff", Comment: "#8b949e",
		Number: "#79c0ff", Func: "#d2a8ff", Op: "#ff7b72", Punct: "#8b949e",
	}
}

// LightCodeStyle 浅色配色。
func LightCodeStyle() CodeStyle {
	return CodeStyle{
		Bg: "#ffffff", GutterBg: "#f6f8fa", GutterText: "#8c959f", GutterActive: "#1f2328",
		CurrentLine: "rgba(60,120,220,0.06)", Selection: "rgba(60,120,220,0.18)", Caret: "#1f2328",
		IndentGuide: "rgba(0,0,0,0.07)", Scrollbar: "rgba(0,0,0,0.20)",
		MinimapBg: "#f6f8fa", MinimapView: "rgba(0,0,0,0.06)", MinimapLine: "rgba(80,100,130,0.45)",
		Text: "#1f2328", Border: "#d6dde8",
		Keyword: "#cf222e", Type: "#0550ae", String: "#0a3069", Comment: "#6e7781",
		Number: "#0550ae", Func: "#8250df", Op: "#cf222e", Punct: "#6e7781",
	}
}

// CodeState 编辑器状态（长期持有：内容、光标、滚动、选区锚点）。
type CodeState struct {
	Title   string
	Lang    string
	Lines   []CodeLine
	Line    int     // 光标行
	Col     int     // 光标列（按 rune 计，含缩进空格）
	Scroll  float32 // 首行偏移（可小数，滚动时长是平滑的）
	Font    float32 // 字号，0 用 12
	Style   *CodeStyle
	SelLine int // 选区锚点行（<0 = 无选区）
	// 回填：最近一帧的可视行区间与状态文本
	First, Last int
	Status      string
}

func codeLineText(ln CodeLine) string {
	if ln.Indent <= 0 {
		return ln.Text
	}
	return strings.Repeat("  ", ln.Indent) + ln.Text
}

func codeInk(k *CodeStyle, kind CodeKind) string {
	switch kind {
	case CodeKeyword:
		return k.Keyword
	case CodeType:
		return k.Type
	case CodeString:
		return k.String
	case CodeComment:
		return k.Comment
	case CodeNumber:
		return k.Number
	case CodeFunc:
		return k.Func
	case CodeOp:
		return k.Op
	case CodePunct:
		return k.Punct
	}
	return k.Text
}

func digitsOf(n int) int {
	d := 1
	for n >= 10 {
		n /= 10
		d++
	}
	return d
}

func clampI(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// codeTail 去掉缩进前缀后的正文（缩进多于实际长度时返回空串，不越界）。
func codeTail(rs []rune, ind int) string {
	n := ind * 2
	if n <= 0 {
		return string(rs)
	}
	if n < len(rs) {
		return string(rs[n:])
	}
	return ""
}

// CodeEditor 画代码编辑器：行号槽 + 代码区 + 小地图 + 滚动条，返回内容是否被修改。
//
// 焦点内自己消费按键：方向键 / Home / End 移光标，字符输入、回车、退格、Tab
// 直接改 st.Lines；滚轮与拖动滚动条改变 st.Scroll（只画可视区域的行）。
func (c *Ctx) CodeEditor(id string, r ui.RectF, st *CodeState, onAction func(name string) bool) bool {
	if st == nil || r.W < 140 || r.H < 60 || len(st.Lines) == 0 {
		return false
	}
	k := st.Style
	if k == nil {
		d := DarkCodeStyle()
		k = &d
	}
	fs := st.Font
	if fs <= 0 {
		fs = 12
	}
	lineH := fs + 5
	cw, _ := c.Measure("0", fs, 400)
	if cw <= 0 {
		cw = fs * 0.6
	}

	// ---- 几何：行号槽 / 代码区 / 小地图 / 滚动条 ----
	gutterW := 14 + float32(digitsOf(len(st.Lines)))*cw + 8
	miniW := float32(0)
	if r.W > 380 {
		miniW = 54
	}
	sbW := float32(6)
	view := ui.Rect(r.X+gutterW, r.Y, r.W-gutterW-miniW-sbW, r.H)
	mini := ui.Rect(r.X+r.W-miniW-sbW, r.Y, miniW, r.H)
	sb := ui.Rect(r.X+r.W-sbW-2, r.Y+4, sbW, r.H-8)
	if view.W < 40 {
		view.W = r.W - gutterW
	}

	rows := int(r.H / lineH)
	if rows < 1 {
		rows = 1
	}
	maxScroll := float32(len(st.Lines) - rows)
	if maxScroll < 0 {
		maxScroll = 0
	}

	// 光标与选区合法化
	if st.Line < 0 {
		st.Line = 0
	}
	if st.Line >= len(st.Lines) {
		st.Line = len(st.Lines) - 1
	}
	cur := []rune(codeLineText(st.Lines[st.Line]))
	if st.Col < 0 {
		st.Col = 0
	}
	if st.Col > len(cur) {
		st.Col = len(cur)
	}

	c.area(id, r)
	c.area(id+":view", view)

	// ---- 滚轮 ----
	if c.inside && insideRect(r, c.mx, c.my) && c.wheel != 0 {
		st.Scroll = clampF(st.Scroll-c.wheel*3, 0, maxScroll)
	}

	// ---- 滚动条：悬停高亮 + 拖动 ----
	sbHot := c.area(id+":sb", sb)
	if c.pressed(id + ":sb") {
		sbHot = true
		if sb.H > 0 {
			st.Scroll = clampF((c.my-sb.Y)/sb.H, 0, 1) * maxScroll
		}
	}

	// ---- 点击代码区：光标跳过去 ----
	follow := false // 光标是否被键盘 / 点击移动过（决定视口要不要跟着跑）
	if c.hit(id + ":view") {
		i := int(st.Scroll) + int((c.my-view.Y)/lineH)
		if i >= 0 && i < len(st.Lines) {
			st.Line = i
			rs := []rune(codeLineText(st.Lines[i]))
			st.Col = int((c.mx - view.X - 6) / cw)
			st.Col = clampI(st.Col, 0, len(rs))
			follow = true
		}
	}

	// ---- 键盘 ----
	changed := false
	if strings.HasPrefix(c.focus, id) {
		c.OwnTab(id)              // 代码编辑器吃掉 Tab（缩进），不进焦点链
		c.SetTextInputRect(view)  // 输入法候选框贴着编辑区
	}
	c.a11y(id, ui.A11yTextField, "editor", "")
	if strings.HasPrefix(c.focus, id) && !c.keysOn {
		c.keysOn = true
		st.Lines, st.Line, st.Col, changed = codeKeys(st, c.keys)
		// 键盘可能改了当前行内容 / 行数（回车拆行、退格并行、插字符），
		// 必须重取当前行与光标再画：否则后面按旧长度截取会越界 panic。
		if len(st.Lines) == 0 {
			return changed
		}
		st.Line = clampI(st.Line, 0, len(st.Lines)-1)
		cur = []rune(codeLineText(st.Lines[st.Line]))
		st.Col = clampI(st.Col, 0, len(cur))
		follow = true
	}

	// 光标跟随：只有光标被键盘 / 点击移动过才把视口拉过去；
	// 滚轮滚动时不抢视口（否则往上一滚就被光标拽回来）。
	if follow {
		if float32(st.Line) < st.Scroll {
			st.Scroll = float32(st.Line)
		} else if float32(st.Line) >= st.Scroll+float32(rows) {
			st.Scroll = float32(st.Line - rows + 1)
		}
	}
	st.Scroll = clampF(st.Scroll, 0, maxScroll)
	first := int(st.Scroll)
	st.First, st.Last = first, first+rows

	// ---- 绘制 ----
	c.S.FillRoundRect(r, 8, k.Bg)
	c.S.StrokeRoundRect(r, 8, 1, k.Border)
	c.S.Clip(r, func() {
		c.S.FillRect(ui.Rect(r.X, r.Y, gutterW, r.H), k.GutterBg)
		if miniW > 0 {
			c.S.FillRect(mini, k.MinimapBg)
		}
	})

	// 缩进导引线
	for i := first; i < len(st.Lines) && i < first+rows; i++ {
		if st.Lines[i].Indent <= 0 {
			continue
		}
		y := view.Y + float32(i-first)*lineH
		for g := 0; g < st.Lines[i].Indent; g++ {
			x := view.X + 10 + float32(g)*2*cw
			c.S.FillRect(ui.Rect(x, y+1, 1, lineH-2), k.IndentGuide)
		}
	}

	// 当前行 + 按行选区
	cy := view.Y + (float32(st.Line)-st.Scroll)*lineH
	c.S.Clip(ui.Rect(view.X, view.Y, view.W, r.H), func() {
		c.S.FillRect(ui.Rect(view.X, cy, view.W, lineH), k.CurrentLine)
		if st.SelLine >= 0 && st.SelLine != st.Line {
			a, b := st.SelLine, st.Line
			if a > b {
				a, b = b, a
			}
			y0 := view.Y + (float32(a)-st.Scroll)*lineH
			h := float32(b-a) * lineH
			c.S.FillRect(ui.Rect(view.X, y0, view.W, h), k.Selection)
		}
	})

	// 行号 + 代码
	c.S.Clip(ui.Rect(r.X, r.Y, r.W-sbW-miniW, r.H), func() {
		for i := first; i < len(st.Lines) && i < first+rows; i++ {
			y := view.Y + float32(i-first)*lineH
			num := itoaSmall(i + 1)
			nw, _ := c.Measure(num, fs-1, 400)
			numInk := k.GutterText
			if i == st.Line {
				numInk = k.GutterActive
			}
			c.Text(r.X+gutterW-8-nw, y, num, fs-1, 400, numInk)
			ln := st.Lines[i]
			c.Text(view.X+6, y, codeLineText(ln), fs, 400, codeInk(k, ln.Kind))
		}
	})

	// 光标（闪烁）
	if strings.HasPrefix(c.focus, id) && int(c.T*2)%2 == 0 && st.Col <= len(cur) {
		cwid, _ := c.Measure(string(cur[:st.Col]), fs, 400)
		x := view.X + 6 + cwid
		if x < view.X+view.W {
			c.S.FillRect(ui.Rect(x, cy+1, 1.5, lineH-2), k.Caret)
		}
	}

	// 小地图
	if miniW > 0 {
		step := 1
		if len(st.Lines) > int(mini.H/2) {
			step = (len(st.Lines) + int(mini.H/2) - 1) / int(max(mini.H/2, 1))
		}
		for i := 0; i < len(st.Lines); i += step {
			y := mini.Y + float32(i)/float32(max(len(st.Lines), 1))*mini.H
			w := float32(len([]rune(codeLineText(st.Lines[i])))) * 0.6
			if w > mini.W-10 {
				w = mini.W - 10
			}
			if w < 2 {
				w = 2
			}
			c.S.FillRect(ui.Rect(mini.X+5, y, w, 1), k.MinimapLine)
		}
		vh := mini.H * float32(rows) / float32(len(st.Lines))
		if vh < 12 {
			vh = 12
		}
		vy := mini.Y + mini.H*st.Scroll/float32(len(st.Lines))
		c.S.FillRect(ui.Rect(mini.X+2, vy, mini.W-4, vh), k.MinimapView)
	}

	// 滚动条
	c.S.FillRoundRect(sb, sbW/2, "rgba(255,255,255,0.05)")
	if maxScroll > 0 {
		hh := sb.H * float32(rows) / float32(len(st.Lines))
		if hh < 20 {
			hh = 20
		}
		y := sb.Y + (sb.H-hh)*(st.Scroll/maxScroll)
		col := k.Scrollbar
		if sbHot {
			col = k.GutterActive
		}
		c.S.FillRoundRect(ui.Rect(sb.X, y, sbW, hh), sbW/2, col)
	}
	return changed
}

// codeKeys 处理编辑器键盘（返回新的行列表与光标位置，以及内容是否被修改）。
func codeKeys(st *CodeState, keys []KeyEvent) ([]CodeLine, int, int, bool) {
	lines, ln, col := st.Lines, st.Line, st.Col
	changed := false
	lineText := func(i int) []rune { return []rune(codeLineText(lines[i])) }
	setText := func(i int, rs []rune) { lines[i].Text = codeTail(rs, lines[i].Indent) }
	for _, ev := range keys {
		if ln < 0 || ln >= len(lines) {
			break
		}
		rs := lineText(ln)
		if col > len(rs) {
			col = len(rs)
		}
		switch {
		case ev.Rune > 0:
			rs = append(rs[:col], append([]rune{ev.Rune}, rs[col:]...)...)
			col++
			setText(ln, rs)
			changed = true
		case ev.Key == "backspace":
			switch {
			case col > 0:
				rs = append(rs[:col-1], rs[col:]...)
				col--
				setText(ln, rs)
				changed = true
			case ln > 0:
				prev := lineText(ln - 1)
				col = len(prev)
				merged := append(prev, rs[min(lines[ln].Indent*2, len(rs)):]...)
				lines[ln-1].Text = codeTail(merged, lines[ln-1].Indent)
				lines = append(lines[:ln], lines[ln+1:]...)
				ln--
				changed = true
			}
		case ev.Key == "delete":
			if col < len(rs) {
				rs = append(rs[:col], rs[col+1:]...)
				setText(ln, rs)
				changed = true
			} else if ln < len(lines)-1 {
				nxt := lineText(ln + 1)
				merged := append(rs, nxt[min(lines[ln+1].Indent*2, len(nxt)):]...)
				lines[ln].Text = codeTail(merged, lines[ln].Indent)
				lines = append(lines[:ln+1], lines[ln+2:]...)
				changed = true
			}
		case ev.Key == "enter":
			head := append([]rune{}, rs[:col]...)
			tail := append([]rune{}, rs[col:]...)
			lines[ln].Text = codeTail(head, lines[ln].Indent)
			ind := lines[ln].Indent
			newLine := CodeLine{Indent: ind, Kind: lines[ln].Kind, Text: string(tail)}
			lines = append(lines, CodeLine{})
			copy(lines[ln+2:], lines[ln+1:])
			lines[ln+1] = newLine
			ln++
			col = 0
			changed = true
		case ev.Key == "tab":
			rs = append(rs[:col], append([]rune{' ', ' '}, rs[col:]...)...)
			col += 2
			setText(ln, rs)
			changed = true
		case ev.Key == "up":
			if ln > 0 {
				ln--
				col = clampI(col, 0, len(lineText(ln)))
			}
		case ev.Key == "down":
			if ln < len(lines)-1 {
				ln++
				col = clampI(col, 0, len(lineText(ln)))
			}
		case ev.Key == "left":
			if col > 0 {
				col--
			} else if ln > 0 {
				ln--
				col = len(lineText(ln))
			}
		case ev.Key == "right":
			if col < len(rs) {
				col++
			} else if ln < len(lines)-1 {
				ln++
				col = 0
			}
		case ev.Key == "home":
			col = lines[ln].Indent * 2
		case ev.Key == "end":
			col = len(rs)
		}
	}
	if len(lines) == 0 {
		lines, ln, col = st.Lines, 0, 0
	}
	return lines, ln, col, changed
}

// itoaSmall 非负整数转字符串（避免为一行行号引 fmt）。
func itoaSmall(n int) string {
	if n <= 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
