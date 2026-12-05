// guis — softui：终端 / 代码编辑器组件的回归测试。
//
// 重点盯「键盘改了内容后仍按旧长度截取光标前缀」这类越界：
// 回车拆行 / 退格并行 / 左右移行都会改变当前行长度。

package softui

import (
	"testing"

	"github.com/2252688138/Guis/ui"
)

// TestCodeEditorTyping 连续键盘编辑：不许 panic，光标不许越出当前行。
func TestCodeEditorTyping(t *testing.T) {
	c := newTestCtx(900, 600)
	st := &CodeState{Lang: "Go", SelLine: -1, Lines: []CodeLine{
		{0, "package main", CodeKeyword},
		{1, "x := 1", CodeText},
		{0, "// 注释", CodeComment},
	}}
	r := ui.Rect(20, 20, 640, 300)
	c.FocusOn("ed")

	keys := []KeyEvent{
		{Key: "down"}, {Key: "end"}, {Key: "enter"},
		{Rune: 'a'}, {Key: "tab"}, {Key: "backspace"}, {Key: "backspace"},
		{Key: "up"}, {Key: "home"}, {Key: "enter"}, {Key: "delete"},
		{Key: "left"}, {Key: "right"}, {Key: "down"}, {Key: "up"},
		{Rune: '中'}, {Key: "backspace"}, {Key: "end"},
	}
	for i, ev := range keys {
		c.OnKey(ev)
		frame(c, func() { c.CodeEditor("ed", r, st, nil) })
		if len(st.Lines) == 0 {
			t.Fatalf("第 %d 个按键后行被清空", i)
		}
		st.Line = clampI(st.Line, 0, len(st.Lines)-1)
		if n := len([]rune(codeLineText(st.Lines[st.Line]))); st.Col > n {
			t.Fatalf("第 %d 个按键后光标越界: col=%d 行长=%d", i, st.Col, n)
		}
	}

	// 回车应该真的插了一行
	if len(st.Lines) <= 3 {
		t.Fatalf("回车未插入新行: %d", len(st.Lines))
	}
}

// TestCodeEditorWheelScroll 滚轮改变首行偏移并在边界处夹紧。
func TestCodeEditorWheelScroll(t *testing.T) {
	c := newTestCtx(900, 600)
	lines := make([]CodeLine, 200)
	for i := range lines {
		lines[i] = CodeLine{Text: "line", Kind: CodeText}
	}
	st := &CodeState{Lines: lines, SelLine: -1}
	r := ui.Rect(20, 20, 640, 200)
	c.OnPointerMove(r.X+40, r.Y+40, true)
	c.OnWheel(-8)
	frame(c, func() { c.CodeEditor("ed", r, st, nil) })
	if st.Scroll <= 0 {
		t.Fatalf("滚轮未滚动: %v", st.Scroll)
	}
	c.OnWheel(40)
	frame(c, func() { c.CodeEditor("ed", r, st, nil) })
	if st.Scroll != 0 {
		t.Fatalf("滚动未夹紧到 0: %v", st.Scroll)
	}
}

// TestTerminalTyping 终端：字符输入 + 回车回调 + 历史 + 越界保护。
func TestTerminalTyping(t *testing.T) {
	c := newTestCtx(900, 600)
	st := &TermState{Sel: -1}
	var got []string
	r := ui.Rect(20, 20, 600, 320)
	c.FocusOn("term")

	for _, ev := range []KeyEvent{{Rune: 'l'}, {Rune: 's'}, {Key: "enter"}} {
		c.OnKey(ev)
		frame(c, func() { c.Terminal("term", r, st, func(cmd string) { got = append(got, cmd) }) })
	}
	if len(got) != 1 || got[0] != "ls" {
		t.Fatalf("回车回调异常: %v", got)
	}
	if st.Input != "" || st.Caret != 0 {
		t.Fatalf("回车后输入行未清空: %q caret=%d", st.Input, st.Caret)
	}

	// 历史 / 退格 / 左右 / Delete / Esc 连续操作不许越界
	for _, ev := range []KeyEvent{{Key: "up"}, {Key: "backspace"}, {Key: "left"}, {Key: "delete"}, {Key: "esc"}} {
		c.OnKey(ev)
		frame(c, func() { c.Terminal("term", r, st, func(cmd string) { got = append(got, cmd) }) })
		if n := len([]rune(st.Input)); st.Caret > n {
			t.Fatalf("终端光标越界: caret=%d 行长=%d", st.Caret, n)
		}
	}
}

// TestTerminalScrollback 输出超一屏时滚轮回看，且夹紧在 [0, maxScroll]。
func TestTerminalScrollback(t *testing.T) {
	c := newTestCtx(900, 600)
	st := &TermState{Sel: -1}
	for i := 0; i < 120; i++ {
		st.Lines = append(st.Lines, TermLine{Text: "line", Color: TermText})
	}
	r := ui.Rect(20, 20, 600, 300)
	c.OnPointerMove(r.X+40, r.Y+80, true)
	c.OnWheel(5)
	frame(c, func() { c.Terminal("term", r, st, nil) })
	if st.Scroll <= 0 {
		t.Fatalf("滚轮未回看: %v", st.Scroll)
	}
	c.OnWheel(-200)
	frame(c, func() { c.Terminal("term", r, st, nil) })
	if st.Scroll != 0 {
		t.Fatalf("回看未夹紧到 0: %v", st.Scroll)
	}
}
