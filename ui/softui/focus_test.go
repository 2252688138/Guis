// guis — softui：焦点链 / 无障碍语义 / 输入法候选条 / 菜单 的回归测试。

package softui

import (
	"testing"

	"github.com/2252688138/Guis/ui"
)

// clickAt 模拟一次左键点击（命中区来自上一帧）。
func clickAt(c *Ctx, x, y float32) {
	c.OnPointerDown(x, y)
	c.OnPointerUp(x, y)
}

// rectOf 取本帧登记过的命中区（测试里用来点某个控件）。
func rectOf(c *Ctx, id string) (ui.RectF, bool) { return c.hitRect(id) }

// TestTabFocusChain Tab 正向循环（绘制顺序）、反向、越界环绕。
func TestTabFocusChain(t *testing.T) {
	c := newTestCtx(400, 240)
	draw := func() {
		c.Button("a", ui.Rect(10, 10, 80, 28), "A", Primary)
		c.Button("b", ui.Rect(10, 50, 80, 28), "B", Primary)
		c.Button("c", ui.Rect(10, 90, 80, 28), "C", Primary)
	}
	frame(c, draw)
	frame(c, draw) // 焦点顺序取自上一帧命中区，需要先有一帧

	want := []string{"a", "b", "c", "a"}
	for i, id := range want {
		c.OnKey(KeyEvent{Key: "tab"})
		frame(c, draw)
		if got := c.FocusID(); got != id {
			t.Fatalf("第 %d 次 Tab 焦点=%q，期望 %q", i+1, got, id)
		}
	}
	c.OnKey(KeyEvent{Key: "tab", Shift: true})
	frame(c, draw)
	if got := c.FocusID(); got != "c" {
		t.Fatalf("Shift+Tab 焦点=%q，期望 c", got)
	}
	if !c.KeyboardNav() {
		t.Fatal("键盘切换焦点后 KeyboardNav 应为 true")
	}
}

// TestFocusByClickNoRing 鼠标点焦点不显示焦点环；键盘操作后才显示。
func TestFocusByClickNoRing(t *testing.T) {
	c := newTestCtx(400, 240)
	draw := func() { c.Button("ok", ui.Rect(20, 20, 90, 30), "OK", Primary) }
	frame(c, draw)
	c.OnPointerMove(60, 34, true)
	clickAt(c, 60, 34)
	frame(c, draw)
	if c.FocusID() != "ok" {
		t.Fatalf("点击后焦点=%q，期望 ok", c.FocusID())
	}
	if c.KeyboardNav() || c.FocusRingVisible() {
		t.Fatal("鼠标点击后不应显示焦点环")
	}
	c.OnKey(KeyEvent{Key: "tab"})
	frame(c, draw)
	if !c.FocusRingVisible() {
		t.Fatal("键盘操作后焦点环应可见")
	}
}

// TestFocusEscAndEnter Esc 清焦点；Enter 等价于点击焦点控件。
func TestFocusEscAndEnter(t *testing.T) {
	c := newTestCtx(400, 240)
	clicked := 0
	draw := func() {
		if c.Button("go", ui.Rect(20, 20, 90, 30), "GO", Primary) {
			clicked++
		}
	}
	frame(c, draw)
	c.OnKey(KeyEvent{Key: "tab"})
	frame(c, draw)
	if c.FocusID() != "go" {
		t.Fatalf("焦点=%q，期望 go", c.FocusID())
	}
	c.OnKey(KeyEvent{Key: "enter"})
	frame(c, draw)
	if clicked != 1 {
		t.Fatalf("回车未激活按钮，clicked=%d", clicked)
	}
	c.OnKey(KeyEvent{Key: "esc"})
	frame(c, draw)
	if c.FocusID() != "" {
		t.Fatalf("Esc 后焦点应为空，实际 %q", c.FocusID())
	}
}

// TestInputTabLeaves 输入框不吞 Tab：Tab 仍能把焦点移走，且不插入字符。
func TestInputTabLeaves(t *testing.T) {
	c := newTestCtx(400, 240)
	txt := ""
	draw := func() {
		c.Input("in", ui.Rect(10, 10, 180, 30), &txt, "输入")
		c.Button("next", ui.Rect(10, 60, 90, 28), "NEXT", Primary)
	}
	frame(c, draw)
	frame(c, draw)
	c.FocusOn("in")
	frame(c, draw)
	c.OnKey(KeyEvent{Key: "tab"})
	frame(c, draw)
	if got := c.FocusID(); got != "next" {
		t.Fatalf("Tab 后焦点=%q，期望 next", got)
	}
	if txt != "" {
		t.Fatalf("Tab 不应写进输入框，实际 %q", txt)
	}
}

// TestCodeEditorOwnsTab 代码编辑器声明吃掉 Tab（缩进），焦点链不抢。
func TestCodeEditorOwnsTab(t *testing.T) {
	c := newTestCtx(900, 400)
	st := &CodeState{Lang: "Go", SelLine: -1, Lines: []CodeLine{
		{0, "package main", CodeKeyword},
		{0, "func main() {}", CodeText},
	}}
	draw := func() { c.CodeEditor("ed", ui.Rect(20, 20, 640, 300), st, nil) }
	frame(c, draw)
	c.FocusOn("ed")
	frame(c, draw)
	c.OnKey(KeyEvent{Key: "tab"})
	frame(c, draw)
	if got := c.FocusID(); got != "ed" {
		t.Fatalf("Tab 后焦点=%q，代码编辑器应自己吃掉 Tab", got)
	}
}

// TestA11yTreeAndInvoke 内置控件导出语义；A11yInvoke 等价点击。
func TestA11yTreeAndInvoke(t *testing.T) {
	c := newTestCtx(500, 240)
	on := false
	clicked := 0
	draw := func() {
		if c.Button("save", ui.Rect(10, 10, 100, 30), "保存", Primary) {
			clicked++
		}
		c.Switch("sw", 20, 60, &on)
		c.Checkbox("cb", "记住我", 20, 100, &on)
	}
	frame(c, draw)
	tree := c.A11yTree()
	if len(tree) < 3 {
		t.Fatalf("无障碍导出为空或过少: %d", len(tree))
	}
	var save *A11yItem
	for i := range tree {
		if tree[i].ID == "save" {
			save = &tree[i]
		}
	}
	if save == nil || save.Role != ui.A11yButton || save.Name != "保存" || save.Action == "" {
		t.Fatalf("save 语义不对: %+v", save)
	}
	if save.Rect.W <= 0 {
		t.Fatalf("save 矩形缺失: %+v", save.Rect)
	}
	if hit := c.A11yHit(40, 20); hit == nil || hit.ID != "save" {
		t.Fatalf("A11yHit 未命中 save: %+v", hit)
	}
	if !c.A11yInvoke("save") {
		t.Fatal("A11yInvoke 返回 false")
	}
	frame(c, draw)
	if clicked != 1 {
		t.Fatalf("A11yInvoke 未触发点击，clicked=%d", clicked)
	}
}

// testIMEHost 记录最近一次上报的光标矩形。
type testIMEHost struct {
	got   bool
	x, y  float32
	w, h  float32
	count int
}

func (m *testIMEHost) SetTextInputRect(x, y, w, h float32) {
	m.got, m.x, m.y, m.w, m.h = true, x, y, w, h
	m.count++
}

// TestIMEHostReporting 聚焦输入框时每帧上报矩形；失焦后不再上报。
func TestIMEHostReporting(t *testing.T) {
	c := newTestCtx(500, 240)
	h := &testIMEHost{}
	c.SetIMEHost(h)
	txt := ""
	draw := func() { c.Input("in", ui.Rect(30, 40, 200, 30), &txt, "输入") }

	frame(c, draw)
	if h.got {
		t.Fatal("未聚焦时不应上报输入法矩形")
	}
	c.FocusOn("in")
	frame(c, draw)
	if !h.got || h.x != 30 || h.y != 40 || h.w != 200 || h.h != 30 {
		t.Fatalf("上报矩形不对: (%v,%v,%v,%v)", h.x, h.y, h.w, h.h)
	}
	before := h.count
	c.FocusOn("")
	frame(c, draw)
	if h.count != before {
		t.Fatal("失焦后不应再上报")
	}
}

// TestCandidateBarPick 内嵌候选条：画出来、可点选、回调拿到下标。
func TestCandidateBarPick(t *testing.T) {
	c := newTestCtx(500, 240)
	picked := -1
	c.SetOnCandidatePick(func(i int) { picked = i })
	txt := ""
	draw := func() { c.Input("in", ui.Rect(30, 40, 200, 30), &txt, "输入") }

	c.FocusOn("in")
	c.SetCandidates([]string{"你好", "拟好", "尼号"})
	frame(c, draw)
	if len(c.Candidates()) != 3 {
		t.Fatalf("候选数=%d", len(c.Candidates()))
	}
	r, ok := rectOf(c, candidateID(1))
	if !ok {
		t.Fatal("候选条未登记命中区")
	}
	clickAt(c, r.X+r.W/2, r.Y+r.H/2)
	frame(c, draw)
	if picked != 1 {
		t.Fatalf("候选点选回调=%d，期望 1", picked)
	}
	if len(c.A11yTree()) == 0 {
		t.Fatal("候选条应参与无障碍导出")
	}
}

// TestPopupMenuPick 弹出菜单点选后关闭并回调下标。
func TestPopupMenuPick(t *testing.T) {
	c := newTestCtx(500, 300)
	open := true
	picked := -1
	draw := func() {
		c.PopupMenu("m", ui.Rect(20, 20, 100, 28), []string{"打开", "另存为", "关闭"}, &open,
			func(i int) { picked = i })
	}
	frame(c, draw)
	r, ok := rectOf(c, "m#1")
	if !ok {
		t.Fatal("菜单项未登记命中区")
	}
	clickAt(c, r.X+r.W/2, r.Y+r.H/2)
	frame(c, draw)
	if picked != 1 || open {
		t.Fatalf("picked=%d open=%v", picked, open)
	}
}
