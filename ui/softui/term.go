// guis — softui：CPU 自绘终端控件（对齐 GPU 版 ui.Terminal）
//
// 与 GPU 版共用同一套视觉语言：标题条 + 三颗窗口灯 / 回看滚动 / 行内颜色槽 /
// 输入行带闪烁光标 / 输入法组字预览 / 上下键翻历史。区别只在绘制：
// 这里全部由 ui.Surface 逐像素光栅，与 GPU 控件并存于同一套主题。

package softui

import (
	"strings"

	"github.com/2252688138/Guis/ui"
)

// TermColor 终端行的语义色槽（对应 GPU 版 ANSI 调色板里最常用的一档）。
type TermColor int

const (
	// TermText 默认前景色。
	TermText TermColor = iota
	// TermOK 成功（绿）。
	TermOK
	// TermWarn 警告（黄）。
	TermWarn
	// TermErr 错误（红）。
	TermErr
	// TermAccent 强调（蓝）。
	TermAccent
	// TermDim 弱化（灰）。
	TermDim
)

// TermLine 一行终端输出（提示符 + 正文 + 颜色槽）。
type TermLine struct {
	Prompt string
	Text   string
	Color  TermColor
}

// TermStyle 终端配色；nil 时用 DarkTermStyle()。
type TermStyle struct {
	Bg, Bar, Border string
	Fg, Dim, Prompt string
	Cursor, Sel     string
	OK, Warn, Err   string
	Accent          string
}

// DarkTermStyle 深色终端配色（与 galleryCPU、GPU 版终端同色）。
func DarkTermStyle() TermStyle {
	return TermStyle{
		Bg: "#0b1020", Bar: "#1b2438", Border: "#243352",
		Fg: "#d7deea", Dim: "#6d7d9c", Prompt: "#28c76f",
		Cursor: "#4c8dff", Sel: "rgba(76,141,255,0.20)",
		OK: "#28c76f", Warn: "#ffab2e", Err: "#ff5f5f", Accent: "#4c8dff",
	}
}

// LightTermStyle 浅色终端配色。
func LightTermStyle() TermStyle {
	return TermStyle{
		Bg: "#ffffff", Bar: "#eef2f8", Border: "#d6dde8",
		Fg: "#1f2328", Dim: "#8b949e", Prompt: "#1a7f37",
		Cursor: "#1f2328", Sel: "rgba(60,120,220,0.22)",
		OK: "#1a7f37", Warn: "#9a6700", Err: "#cf222e", Accent: "#0969da",
	}
}

// TermState 终端状态（长期持有：内容 / 输入 / 光标 / 回看偏移 / 历史 / 选中行）。
type TermState struct {
	Title  string
	Lines  []TermLine
	Input  string
	Caret  int     // 光标位置（按 rune 计）
	Scroll float32 // 回看偏移（行，0 = 贴底）
	Font   float32 // 字号，0 用 12
	Style  *TermStyle
	Hist   []string // 历史命令
	HistN  int      // 历史游标（len(Hist) = 正在输入新行）
	Sel    int      // 选中行（绝对行号，<0 表示未选）
	// 最近一帧回填的可视行列
	Rows, Cols int
}

func termInk(t *TermStyle, k TermColor) string {
	switch k {
	case TermOK:
		return t.OK
	case TermWarn:
		return t.Warn
	case TermErr:
		return t.Err
	case TermAccent:
		return t.Accent
	case TermDim:
		return t.Dim
	}
	return t.Fg
}

// Terminal 画一个终端控件（标题条 + 回看区 + 输入行），返回本帧是否提交过命令。
//
// onRun 在输入行按回车时回调，由调用方决定怎么执行；焦点内的按键（字符 / 退格 /
// 左右 / Home / End / ↑↓ 历史 / 回车）全部在这里消费，调用方不用再处理键盘。
func (c *Ctx) Terminal(id string, r ui.RectF, st *TermState, onRun func(cmd string)) bool {
	if st == nil || r.W < 80 || r.H < 90 {
		return false
	}
	t := st.Style
	if t == nil {
		d := DarkTermStyle()
		t = &d
	}
	fs := st.Font
	if fs <= 0 {
		fs = 12
	}
	lineH := fs + 5
	if st.Sel == 0 && len(st.Lines) == 0 {
		st.Sel = -1
	}

	// ---- 几何 ----
	barH := float32(26)
	body := ui.Rect(r.X+2, r.Y+barH, r.W-4, r.H-barH-38)
	if body.H < lineH*2 {
		body.H = lineH * 2
	}
	inRow := ui.Rect(r.X+2, r.Y+r.H-34, r.W-4, 30)

	rows := int(body.H / lineH)
	if rows < 1 {
		rows = 1
	}
	st.Rows = rows
	if cw, _ := c.Measure("0", fs, 400); cw > 0 {
		st.Cols = int((body.W - 24) / cw)
	}
	maxScroll := float32(len(st.Lines) - rows)
	if maxScroll < 0 {
		maxScroll = 0
	}
	st.Scroll = clampF(st.Scroll, 0, maxScroll)

	// ---- 命中 / 滚轮 ----
	c.area(id, r)
	c.area(id+":body", body)
	c.area(id+":in", inRow)
	if c.inside && insideRect(body, c.mx, c.my) && c.wheel != 0 {
		st.Scroll = clampF(st.Scroll+c.wheel*3, 0, maxScroll)
	}

	first := len(st.Lines) - rows - int(st.Scroll)
	if first < 0 {
		first = 0
	}
	end := len(st.Lines) - int(st.Scroll)
	if end > len(st.Lines) {
		end = len(st.Lines)
	}
	if end < first {
		end = first
	}

	// 点击输出区：选中一行（配合 Ctrl+C 的回看选中）
	if c.hit(id + ":body") {
		i := first + int((c.my-body.Y)/lineH)
		if i >= 0 && i < len(st.Lines) {
			st.Sel = i
		} else {
			st.Sel = -1
		}
	}

	// ---- 键盘：只在本控件持焦时消费（keysOn 保证本帧只被消费一次）----
	submitted := false
	if strings.HasPrefix(c.focus, id) && !c.keysOn {
		c.keysOn = true
		rs := []rune(st.Input)
		if st.Caret < 0 {
			st.Caret = 0
		}
		if st.Caret > len(rs) {
			st.Caret = len(rs)
		}
		for _, ev := range c.keys {
			switch {
			case ev.Rune > 0:
				rs = append(rs[:st.Caret], append([]rune{ev.Rune}, rs[st.Caret:]...)...)
				st.Caret++
			case ev.Key == "backspace":
				if st.Caret > 0 {
					rs = append(rs[:st.Caret-1], rs[st.Caret:]...)
					st.Caret--
				}
			case ev.Key == "delete":
				if st.Caret < len(rs) {
					rs = append(rs[:st.Caret], rs[st.Caret+1:]...)
				}
			case ev.Key == "left":
				if st.Caret > 0 {
					st.Caret--
				}
			case ev.Key == "right":
				if st.Caret < len(rs) {
					st.Caret++
				}
			case ev.Key == "home":
				st.Caret = 0
			case ev.Key == "end":
				st.Caret = len(rs)
			case ev.Key == "esc":
				rs = rs[:0]
				st.Caret = 0
			case ev.Key == "up": // 翻历史（更旧的命令）
				if len(st.Hist) > 0 {
					if st.HistN > 0 {
						st.HistN--
					}
					rs = []rune(st.Hist[st.HistN])
					st.Caret = len(rs)
				}
			case ev.Key == "down": // 翻历史（更新 / 回到空行）
				if st.HistN < len(st.Hist) {
					st.HistN++
					if st.HistN == len(st.Hist) {
						rs = rs[:0]
					} else {
						rs = []rune(st.Hist[st.HistN])
					}
					st.Caret = len(rs)
				}
			case ev.Key == "enter":
				cmd := strings.TrimSpace(string(rs))
				if cmd != "" {
					if len(st.Hist) == 0 || st.Hist[len(st.Hist)-1] != cmd {
						st.Hist = append(st.Hist, cmd)
					}
					st.HistN = len(st.Hist)
					if onRun != nil {
						onRun(cmd)
						submitted = true
					}
				}
				rs = rs[:0]
				st.Caret = 0
				st.Scroll = 0
			}
		}
		st.Input = string(rs)
		st.Scroll = clampF(st.Scroll, 0, maxScroll)
	}

	// ---- 绘制 ----
	c.S.FillRoundRect(r, 8, t.Bg)
	c.S.StrokeRoundRect(r, 8, 1, t.Border)
	bar := ui.Rect(r.X, r.Y, r.W, barH)
	c.S.Clip(r, func() {
		c.S.FillRoundRect(bar, 8, t.Bar)
		c.S.FillRect(ui.Rect(bar.X, bar.Y+barH/2, bar.W, barH/2), t.Bar)
	})
	title := st.Title
	if title == "" {
		title = "terminal"
	}
	c.Text(bar.X+10, bar.Y+6, title, 10.5, 600, t.Dim)
	for i, col := range []string{"#ff5f5f", "#ffab2e", "#28c76f"} {
		c.S.FillCircle(bar.X+bar.W-16-float32(i)*14, bar.Y+barH/2, 4, col)
	}

	// 输出区
	c.S.Clip(body, func() {
		y := body.Y + 2
		for i := first; i < end; i++ {
			ln := st.Lines[i]
			if i == st.Sel {
				c.S.FillRect(ui.Rect(body.X, y-1, body.W, lineH), t.Sel)
			}
			x := body.X + 10
			if ln.Prompt != "" {
				c.Text(x, y, ln.Prompt, fs, 600, t.Prompt)
				w, _ := c.Measure(ln.Prompt, fs, 600)
				x += w
			}
			c.Text(x, y, ln.Text, fs, 400, termInk(t, ln.Color))
			y += lineH
		}
	})

	// 回看滚动条（内容不超一屏不画）
	if maxScroll > 0 {
		sb := ui.Rect(body.X+body.W-6, body.Y+4, 4, body.H-8)
		c.S.FillRoundRect(sb, 2, "rgba(255,255,255,0.06)")
		hh := sb.H * float32(rows) / float32(len(st.Lines)+1)
		if hh < 18 {
			hh = 18
		}
		ratio := 1 - st.Scroll/maxScroll
		y := sb.Y + (sb.H-hh)*ratio
		c.S.FillRoundRect(ui.Rect(sb.X, y, sb.W, hh), 2, t.Dim)
	}

	// 输入行
	c.S.FillRect(ui.Rect(r.X+10, inRow.Y-6, r.W-20, 1), t.Border)
	tx := inRow.X + 10
	c.Text(tx, inRow.Y+6, "$", fs, 600, t.Prompt)
	pw, _ := c.Measure("$ ", fs, 600)
	tx += pw
	focused := strings.HasPrefix(c.focus, id)
	if focused {
		c.OwnTab(id)                 // Tab 不参与焦点链，留给终端补全
		c.SetTextInputRect(inRow)    // 候选框要贴着输入行
	}
	c.a11y(id, ui.A11yTextField, "terminal", st.Input)
	rs := []rune(st.Input)
	if st.Caret > len(rs) {
		st.Caret = len(rs)
	}
	c.S.Clip(ui.Rect(inRow.X, inRow.Y, max(inRow.W-124, 20), inRow.H), func() {
		c.Text(tx, inRow.Y+6, st.Input, fs, 400, t.Fg)
		cw, _ := c.Measure(string(rs[:st.Caret]), fs, 400)
		switch {
		case c.composing != "" && focused:
			// 输入法组字中：预览串画在光标处，带下划线（与 GPU 版一致）
			w, _ := c.Measure(c.composing, fs, 400)
			c.Text(tx+cw, inRow.Y+6, c.composing, fs, 400, t.Accent)
			c.S.FillRect(ui.Rect(tx+cw, inRow.Y+5+fs+2, w, 1.5), t.Accent)
		case focused && int(c.T*2)%2 == 0:
			c.S.FillRect(ui.Rect(tx+cw, inRow.Y+5, 1.5, fs+4), t.Cursor)
		}
		if st.Input == "" && c.composing == "" {
			c.Text(tx, inRow.Y+6, "输入命令后按回车…", fs, 400, t.Dim)
		}
	})
	c.TextRight(ui.Rect(inRow.X, inRow.Y, inRow.W-12, inRow.H), "Enter 执行 · ↑↓ 历史 · 滚轮回看", 10, 400, t.Dim)
	return submitted
}
