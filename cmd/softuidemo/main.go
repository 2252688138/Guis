// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

// softuidemo —— softui 纯 CPU 组件库的完整示例（仪表盘）。
//
//	go run ./cmd/softuidemo                 # 开窗口交互
//	go run ./cmd/softuidemo -png out.png    # 离屏渲染一帧存 PNG（不开窗口，方便看效果 / 做回归）
//
// 整窗只有一张 ui.Surface：侧栏、页签、统计卡、折线、环形、表格、开关、滑块、
// 输入框全部由 softui 在 CPU 上逐像素光栅，框架只把脏矩形当纹理贴上去。
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// state 演示界面的全部状态（UI 线程独占）。
type state struct {
	dark     bool
	nav      int
	tab      int
	seg      int
	auto     bool
	remember bool
	volume   float32
	ratio    int
	name     string
	rowSel   int
	status   string
}

var (
	st   = &state{dark: true, auto: true, remember: true, volume: 0.62, ratio: 1, name: "极慧"}
	surf *ui.Surface
	ctx  *softui.Ctx
)

// navItems 侧栏导航。
var navItems = []softui.NavItem{
	{Glyph: "◆", Label: "概览", Desc: "实时指标"},
	{Glyph: "◆", Label: "数据源", Desc: "连接与同步"},
	{Glyph: "◆", Label: "告警", Desc: "3 条待处理"},
	{Glyph: "◆", Label: "设置", Desc: "外观与行为"},
}

// series 折线图两条序列。
var series = [][]float32{
	{3, 6, 5, 9, 7, 12, 10, 14, 13, 17},
	{1, 2, 2, 3, 4, 3, 5, 6, 6, 7},
}

// tableRows 表格数据。
var tableRows = [][]string{
	{"api-gateway", "正常", "8,204"},
	{"worker-01", "告警", "312"},
	{"worker-02", "正常", "1,904"},
	{"cache-redis", "正常", "5,128"},
	{"db-primary", "离线", "0"},
}

func palette() softui.Palette {
	if st.dark {
		return softui.Dark()
	}
	return softui.Light()
}

func main() {
	pngPath := flag.String("png", "", "把一帧界面渲染成 PNG 后退出（离屏渲染，不开窗口）")
	fw := flag.Int("w", 1180, "窗口宽度")
	fh := flag.Int("h", 820, "窗口高度")
	flag.Parse()
	if *pngPath != "" {
		if err := snapshot(*pngPath, *fw, *fh); err != nil {
			fmt.Fprintln(os.Stderr, "渲染失败：", err)
			os.Exit(1)
		}
		fmt.Println("已写入", *pngPath)
		return
	}
	ui.SetEntry(func() (ui.Options, func() *ui.Node) {
		return ui.Options{
			Title:      "softui · 纯 CPU 组件库",
			Width:      *fw,
			Height:     *fh,
			Background: softui.Dark().BG,
		}, view
	})
	ui.Main()
}

// syncSurface 让画布逻辑尺寸跟随窗口（Surface 不会自动跟随节点尺寸）。
//
// 绘制挂在 Surface 自己的帧回调里：框架渲染 Surface 时会先开帧、调 OnFrame、再关帧
// 并上传脏矩形。如果在 view() 里手动 BeginFrame/EndFrame，会和内部帧边界抢缓冲，
// 结果就是窗口一片空白（只剩 Surface 底色）。
func syncSurface(w, h int) *ui.Surface {
	if surf == nil {
		surf = ui.NewSurface("softui-demo", ui.SurfaceOptions{
			W: w, H: h, Scale: ui.UIScale(), BG: palette().BG,
		})
		ctx = softui.New(surf, palette())
		surf.OnFrame(func(s *ui.Surface, dt float32) {
			sw, sh := s.Size()
			ctx.SetPalette(palette())
			ctx.BeginFrame(dt)
			draw(ctx, float32(sw), float32(sh))
			ctx.EndFrame()
		})
		surf.Animate(true)
	}
	if cw, ch := surf.Size(); cw != w || ch != h {
		surf.Resize(w, h)
	}
	if !surf.Animated() {
		surf.Animate(true)
	}
	return surf
}

// view 每帧返回同一棵节点树：一个铺满窗口的 Surface。
func view() *ui.Node {
	w, h := ui.ViewportW(), ui.ViewportH()
	if w <= 0 || h <= 0 {
		w, h = 1180, 760
	}
	s := syncSurface(int(w), int(h))
	node := ui.SurfaceNode(s, *ui.St().W(float32(w)).H(float32(h)))
	node.OnHoverAt = func(x, y float32) { ctx.OnPointerMove(x, y, true); wake() }
	node.OnClickAt = func(x, y float32) {
		ctx.OnPointerDown(x, y)
		ctx.OnPointerUp(x, y)
		wake()
	}
	node.OnDrag = func(x, y float32) {
		if !ctx.Down() {
			ctx.OnPointerDown(x, y)
		}
		ctx.OnPointerMove(x, y, true)
		wake()
	}
	node.OnScroll = func(dy float32) { ctx.OnWheel(dy); wake() }
	node.OnChar = func(r rune) {
		if r < 32 || r == 127 {
			return
		}
		ctx.OnKey(softui.KeyEvent{Rune: r})
		wake()
	}
	node.OnKey = func(vk uint32) {
		if ev, ok := mapKey(vk); ok {
			ctx.OnKey(ev)
			wake()
		}
	}

	// Surface 节点是唯一可聚焦控件：焦点被抢走就抢回来，键盘才能进到输入框。
	if ui.FocusedKey() != "softui-demo" {
		ui.SetFocus("softui-demo")
	}
	return node
}

// wake 请求下一帧重绘。
func wake() { ui.RequestRedraw() }

// mapKey 虚拟键码 → softui 按键名。
func mapKey(vk uint32) (softui.KeyEvent, bool) {
	switch vk {
	case 8:
		return softui.KeyEvent{Key: "backspace"}, true
	case 9:
		return softui.KeyEvent{Key: "tab"}, true
	case 13:
		return softui.KeyEvent{Key: "enter"}, true
	case 27:
		return softui.KeyEvent{Key: "esc"}, true
	case 35:
		return softui.KeyEvent{Key: "end"}, true
	case 36:
		return softui.KeyEvent{Key: "home"}, true
	case 37:
		return softui.KeyEvent{Key: "left"}, true
	case 39:
		return softui.KeyEvent{Key: "right"}, true
	case 46:
		return softui.KeyEvent{Key: "delete"}, true
	}
	return softui.KeyEvent{}, false
}

// draw 画整页界面。
func draw(c *softui.Ctx, w, h float32) {
	if c.Pal.BG != palette().BG {
		c.SetPalette(palette())
	}
	p := c.Pal
	// 铺一层底色：Surface 自带的 BG 只在首帧擦除时写入，显式填充最稳。
	c.S.FillRect(ui.Rect(0, 0, w, h), p.BG)

	// ---- 侧栏 ----
	c.S.FillRect(ui.Rect(0, 0, 232, h), p.Panel)
	c.S.FillRect(ui.Rect(231.5, 0, 1, h), p.Border)
	c.Text(20, 22, "极·慧", 17, 600, p.Ink)
	c.Text(20, 46, "softui - 纯 CPU 组件库", 11.5, 400, p.Muted)

	if c.NavList("nav", ui.Rect(12, 84, 208, 300), navItems, &st.nav) {
		st.status = "切换到「" + navItems[st.nav].Label + "」"
	}
	c.Divider(ui.Rect(20, h-96, 192, 2))
	c.Text(20, h-78, "深色主题", 13, 400, p.InkSub)
	c.Switch("theme", 156, h-82, &st.dark)
	c.Text(20, h-42, "v1.3.2 - 零顶点 / 零着色器", 11.5, 400, p.Muted)

	// ---- 顶栏 ----
	mainX := float32(252)
	mainW := w - mainX - 24
	c.Tabs("tabs", ui.Rect(mainX, 10, 420, 44), []string{"概览", "明细", "设置"}, &st.tab)
	c.IconButton("theme2", ui.Rect(w-52, 16, 32, 32), "T", false)
	if c.IconButton("refresh", ui.Rect(w-92, 16, 32, 32), "+", false) {
		st.status = "已刷新数据"
	}
	c.TextIn(ui.Rect(w-320, 16, 216, 32), st.status, 12, 400, p.Muted, ui.SurfaceAlignRight)

	// ---- 统计卡 ----
	cw := (mainW - 32) / 3
	c.Stat(ui.Rect(mainX, 68, cw, 78), "请求数", "12,840", "+8.2%", true)
	c.Stat(ui.Rect(mainX+cw+16, 68, cw, 78), "错误率", "0.42%", "-0.11%", false)
	c.Stat(ui.Rect(mainX+2*(cw+16), 68, cw, 78), "平均耗时", "38 ms", "+2 ms", false)

	// ---- 折线卡 ----
	chartW := mainW - 336
	cc := c.Card(ui.Rect(mainX, 164, chartW, 208), "请求趋势", "近 24 小时")
	c.LineChart(ui.Rect(cc.X, cc.Y+4, cc.W, cc.H-18), series, []string{p.Accent, p.Accent2})
	// 图例
	lx := cc.X
	for i, name := range []string{"成功", "失败"} {
		col := p.Accent
		if i == 1 {
			col = p.Accent2
		}
		c.S.FillCircle(lx+4, cc.Y+cc.H-6, 3.5, col)
		c.Text(lx+12, cc.Y+cc.H-14, name, 11.5, 400, p.Muted)
		lx += 64
	}

	// ---- 环形卡 ----
	rc := c.Card(ui.Rect(mainX+chartW+16, 164, 320, 208), "来源分布", "按协议")
	c.Donut(rc.X+86, rc.Y+72, 54, 14, []float32{52, 28, 20}, []string{p.Accent, p.Accent2, p.OK})
	c.TextMid(ui.Rect(rc.X+86-54, rc.Y+18, 108, 108), "100%", 15, 600, p.Ink)
	ly := rc.Y + 16
	for i, kv := range [][2]string{{"HTTPS", "52%"}, {"WS", "28%"}, {"gRPC", "20%"}} {
		col := p.Accent
		switch i {
		case 1:
			col = p.Accent2
		case 2:
			col = p.OK
		}
		c.S.FillRoundRect(ui.Rect(rc.X+180, ly+3, 8, 8), 2, col)
		c.Text(rc.X+194, ly-1, kv[0], 12, 400, p.InkSub)
		c.TextRight(ui.Rect(rc.X+194, ly-1, rc.W-206, 16), kv[1], 12, 500, p.Ink)
		ly += 24
	}
	c.Badge(rc.X+180, rc.Y+96, "实时", "")

	// ---- 表格卡 ----
	bottomY := float32(372)
	bottomH := h - bottomY - 24
	tc := c.Card(ui.Rect(mainX, bottomY, mainW-336, bottomH), "服务实例", "点击行查看详情")
	if r := c.Table("tb", ui.Rect(tc.X, tc.Y, tc.W, tc.H), []softui.Column{
		{Title: "实例"},
		{Title: "状态", Width: 96},
		{Title: "请求", Width: 78, Align: ui.SurfaceAlignRight},
	}, tableRows, &st.rowSel); r >= 0 {
		st.status = "选中 " + tableRows[r][0]
	}

	// ---- 控件卡 ----
	uc := c.Card(ui.Rect(mainX+mainW-320, bottomY, 320, bottomH), "交互控件", "全部由 CPU 绘制")
	c.S.Clip(uc, func() {
		cx := uc.X
		by := uc.Y
		c.SwitchRow("sw-row", "后台同步", "每 5 分钟拉一次", ui.Rect(cx, by, uc.W, 40), &st.auto)
		by += 44
		c.Checkbox("cb", "记住登录状态", cx, by, &st.remember)
		by += 26
		c.Radio("rd0", "紧凑", cx, by, &st.ratio, 0)
		c.Radio("rd1", "标准", cx+80, by, &st.ratio, 1)
		c.Radio("rd2", "宽松", cx+160, by, &st.ratio, 2)
		by += 28
		c.Text(cx, by, "音量", 12, 400, p.InkSub)
		c.TextRight(ui.Rect(cx, by, uc.W, 16), fmt.Sprintf("%.0f%%", st.volume*100), 12, 500, p.Ink)
		by += 18
		c.Slider("vol", ui.Rect(cx, by, uc.W, 24), &st.volume, 0, 1)
		by += 28
		if c.Input("name", ui.Rect(cx, by, uc.W, 32), &st.name, "输入项目名称") {
			st.status = "名称：" + st.name
		}
		by += 40
		c.Segmented("seg", ui.Rect(cx, by, uc.W, 30), []string{"日", "周", "月"}, &st.seg)
		by += 38
		c.Progress(ui.Rect(cx, by, uc.W, 8), 0.62, "", true)
		by += 16
		half := (uc.W - 10) / 2
		if c.Button("save", ui.Rect(cx, by, half, 34), "保存", softui.Primary) {
			st.status = "已保存（" + st.name + "）"
		}
		if c.Button("reset", ui.Rect(cx+half+10, by, half, 34), "重置", softui.Secondary) {
			st.status = "已重置"
		}
	})

	// ---- 轻提示 ----
	if st.status != "" {
		c.Toast(ui.Rect(mainX, h-70, 320, 42), st.status)
	}
}

// snapshot 离屏渲染一帧并写成 PNG（不开窗口，供 CI / 预览使用）。
func snapshot(path string, w, h int) error {
	s := ui.NewSurface("softui-snap", ui.SurfaceOptions{W: w, H: h, Scale: 1, BG: palette().BG})
	c := softui.New(s, palette())
	s.BeginFrame()
	c.BeginFrame(1.0 / 60)
	draw(c, float32(w), float32(h))
	c.EndFrame()
	s.EndFrame()
	dw, dh := s.DeviceSize()
	px := s.Pixels()
	if dw <= 0 || dh <= 0 || len(px) < dw*dh*4 {
		return fmt.Errorf("像素缓冲异常：%d×%d / %d 字节", dw, dh, len(px))
	}
	im := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	copy(im.Pix, px)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, im)
}
