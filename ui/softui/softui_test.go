// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

import (
	"testing"

	"github.com/2252688138/Guis/ui"
)

// newTestCtx 建一块离屏画布与上下文（不需要窗口）。
func newTestCtx(w, h int) *Ctx {
	s := ui.NewSurface("softui-test", ui.SurfaceOptions{W: w, H: h, Scale: 1, BG: "#0a0f1c"})
	return New(s, Dark())
}

// frame 跑一帧（画布与上下文各一层帧边界）。
func frame(c *Ctx, draw func()) {
	c.S.BeginFrame()
	c.BeginFrame(0.016)
	draw()
	c.EndFrame()
	c.S.EndFrame()
}

// TestRenderAllWidgets 所有控件画一遍：不 panic、有光栅产出、像素非全透明。
func TestRenderAllWidgets(t *testing.T) {
	c := newTestCtx(960, 660)
	on, check := true, true
	v := float32(0.4)
	sel := 1
	tab := 0
	listSel := 0
	nav := 0
	txt := "hello"
	off := float32(0)
	frame(c, func() {
		c.Button("b1", ui.Rect(20, 20, 96, 32), "主要", Primary)
		c.Button("b2", ui.Rect(124, 20, 96, 32), "次要", Secondary)
		c.Button("b3", ui.Rect(228, 20, 96, 32), "幽灵", Ghost)
		c.Button("b4", ui.Rect(332, 20, 96, 32), "危险", Danger)
		c.IconButton("i1", ui.Rect(436, 20, 32, 32), "+", true)
		c.Switch("sw", 20, 64, &on)
		c.SwitchRow("swr", "自动更新", "每天检查一次", ui.Rect(20, 96, 380, 44), &on)
		c.Checkbox("cb", "记住我", 20, 152, &check)
		c.Radio("rd1", "选项一", 20, 184, &sel, 0)
		c.Radio("rd2", "选项二", 120, 184, &sel, 1)
		c.Slider("sl", ui.Rect(20, 216, 240, 28), &v, 0, 1)
		c.Segmented("sg", ui.Rect(20, 256, 300, 32), []string{"日", "周", "月"}, &tab)
		c.Progress(ui.Rect(20, 300, 300, 10), 0.62, "", true)
		c.Spinner(ui.Rect(340, 296, 20, 20), "")
		c.Badge(20, 328, "NEW", "")
		c.Badge(84, 328, "1,024", c.Pal.OK)
		c.Tag("tg", "标签", 20, 356, true)
		c.Avatar(40, 420, 18, "极", "")
		c.Divider(ui.Rect(20, 452, 300, 2))
		c.Input("in", ui.Rect(20, 470, 300, 34), &txt, "请输入名称")
		c.Scrollbar("sb", ui.Rect(340, 20, 6, 200), off, 1000, 300)
		c.Toast(ui.Rect(20, 530, 300, 44), "已保存到本地")

		content := c.Card(ui.Rect(380, 20, 560, 300), "运行概览", "近 24 小时")
		if content.W <= 0 || content.H <= 0 {
			t.Fatalf("card content = %+v", content)
		}
		c.Stat(ui.Rect(396, 100, 168, 76), "请求数", "12,840", "+8.2%", true)
		c.Stat(ui.Rect(580, 100, 168, 76), "错误率", "0.42%", "-0.11%", false)
		c.LineChart(ui.Rect(396, 190, 528, 110), [][]float32{
			{3, 6, 4, 9, 7, 12, 10, 14},
			{1, 2, 2, 3, 4, 3, 5, 6},
		}, []string{c.Pal.Accent, c.Pal.Accent2})
		c.BarChart(ui.Rect(600, 100, 320, 76), []float32{4, 8, 6, 10, 7}, nil, "")
		c.Donut(500, 450, 46, 12, []float32{5, 3, 2}, nil)
		c.Sparkline(ui.Rect(600, 450, 120, 32), []float32{1, 3, 2, 5, 4, 7}, "")

		c.Table("tb", ui.Rect(380, 340, 560, 200), []Column{
			{Title: "名称"},
			{Title: "状态", Width: 90},
			{Title: "数量", Width: 70, Align: ui.SurfaceAlignRight},
		}, [][]string{
			{"alpha", "正常", "1,204"},
			{"beta", "告警", "88"},
			{"gamma", "正常", "512"},
			{"delta", "离线", "0"},
		}, &sel)
		c.Tabs("tab", ui.Rect(380, 556, 560, 36), []string{"概览", "明细", "设置"}, &tab)
		c.List("ls", ui.Rect(20, 580, 300, 70), []string{"日志一", "日志二"}, &listSel)
		c.NavList("nav", ui.Rect(700, 580, 240, 70), []NavItem{
			{Glyph: "◆", Label: "首页", Desc: "总览"},
			{Glyph: "◆", Label: "数据", Desc: "明细"},
		}, &nav)
		c.KV(ui.Rect(20, 660-70, 300, 70), [][2]string{{"版本", "1.3.2"}, {"平台", "windows"}})
	})

	if s := c.S; len(s.Pixels()) == 0 {
		t.Fatal("画布没有像素输出")
	}
	if c.S.Rasters() == 0 {
		t.Fatal("没有发生光栅化")
	}
	// 背景之外的像素必须存在（否则等于什么都没画）。
	bg := c.Pal.BG
	_ = bg
	px := c.S.Pixels()
	diff := false
	for i := 0; i < len(px); i += 4 {
		if px[i] != px[0] || px[i+1] != px[1] || px[i+2] != px[2] {
			diff = true
			break
		}
	}
	if !diff {
		t.Fatal("画布内容与背景完全一致，控件没有画出来")
	}
}

// TestButtonClickFlow 按下 → 抬起 → 命中派发（立即模式两帧流程）。
func TestButtonClickFlow(t *testing.T) {
	c := newTestCtx(320, 200)
	clicks := 0
	draw := func() {
		frame(c, func() {
			if c.Button("ok", ui.Rect(20, 20, 100, 36), "OK", Primary) {
				clicks++
			}
		})
	}
	draw()
	c.OnPointerDown(60, 36)
	draw()
	if !c.pressed("ok") {
		t.Fatal("按下后按钮应处于按下态")
	}
	c.OnPointerUp(60, 36)
	draw()
	if clicks != 1 {
		t.Fatalf("点击次数 = %d，期望 1", clicks)
	}
	// 点在按钮外不应触发。
	c.OnPointerDown(300, 180)
	draw()
	c.OnPointerUp(300, 180)
	draw()
	if clicks != 1 {
		t.Fatalf("按钮外点击也触发了，clicks = %d", clicks)
	}
}

// TestSliderDrag 按住拖动改值。
func TestSliderDrag(t *testing.T) {
	c := newTestCtx(320, 120)
	v := float32(0)
	r := ui.Rect(20, 20, 200, 28)
	draw := func() {
		frame(c, func() { c.Slider("sl", r, &v, 0, 1) })
	}
	draw()
	c.OnPointerDown(30, 34)
	draw()
	c.OnPointerMove(150, 34, true)
	draw()
	if v <= 0.2 || v >= 0.95 {
		t.Fatalf("拖动后值 = %.3f，期望落在 (0.2,0.95)", v)
	}
	c.OnPointerUp(150, 34)
	draw()
	if c.Dragging() {
		t.Fatal("抬起后不应仍在拖动")
	}
}

// TestInputTyping 聚焦后键入 / 退格。
func TestInputTyping(t *testing.T) {
	c := newTestCtx(320, 120)
	txt := ""
	r := ui.Rect(10, 10, 220, 32)
	draw := func() bool {
		got := false
		frame(c, func() { got = c.Input("in", r, &txt, "输入") })
		return got
	}
	draw()
	c.FocusOn("in")
	c.OnKey(KeyEvent{Rune: 'h'})
	c.OnKey(KeyEvent{Rune: 'i'})
	if !draw() {
		t.Fatal("输入后应返回 true")
	}
	if txt != "hi" {
		t.Fatalf("文本 = %q，期望 \"hi\"", txt)
	}
	c.OnKey(KeyEvent{Key: "backspace"})
	draw()
	if txt != "h" {
		t.Fatalf("退格后文本 = %q，期望 \"h\"", txt)
	}
	c.OnInput("!")
	draw()
	if txt != "h!" {
		t.Fatalf("粘贴后文本 = %q，期望 \"h!\"", txt)
	}
}

// TestScrollbarClamp 滚动条拖动后偏移被夹在合法区间。
func TestScrollbarClamp(t *testing.T) {
	c := newTestCtx(200, 300)
	track := ui.Rect(180, 20, 6, 200)
	off := float32(900)
	frame(c, func() { off = c.Scrollbar("sb", track, off, 1000, 300) })
	if off > 700 || off < 0 {
		t.Fatalf("偏移 = %.1f，期望落在 [0,700]", off)
	}
}

// TestThemeSwitch 深浅配色切换后画布背景跟随。
func TestThemeSwitch(t *testing.T) {
	c := newTestCtx(200, 120)
	c.SetPalette(Light())
	frame(c, func() { c.Button("b", ui.Rect(10, 10, 80, 30), "浅色", Secondary) })
	if c.Pal.BG != Light().BG {
		t.Fatalf("配色未切换：%q", c.Pal.BG)
	}
	if c.S.Rasters() == 0 {
		t.Fatal("切换配色后没有光栅产出")
	}
}
