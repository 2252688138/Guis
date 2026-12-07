// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

// galleryCPU —— 把「整套 gallery 界面」用 CPU 画一遍的完整示例。
//
//	go run ./cmd/galleryCPU
//
// 与 cmd/gallery 的区别只在绘制方式：
//
//	cmd/gallery   每个控件都是一棵 UI 节点，最终由框架交给 GPU（WGL / WebGL / GLES）
//	              逐顶点合成；
//	cmd/galleryCPU 整窗只有 1 个 ui.Surface：标题栏 / 侧栏 / 卡片 / 图表 / 表格 /
//	              粒子全部是 CPU 逐像素光栅进一块 RGBA 缓冲，框架只把「真正改动过
//	              的矩形」当纹理贴上去 —— 零顶点、零着色器。
//
// 因此这里的按钮、开关、滑块、页签、表格行、hover 高亮、按下反馈、拖拽、主题切换
// 全部是手写的立即模式控件：每帧按绘制顺序登记命中区，点击时倒查命中区派发事件。
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"net/http"
	_ "net/http/pprof"
	"os"
	"strings"
	"time"

	"github.com/2252688138/Guis/internal/text"
	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 界面骨架尺寸（逻辑像素）。
const (
	titleH  float32 = 32 // 自绘标题栏
	menuH   float32 = 36 // 自定义菜单栏
	topH    float32 = titleH + menuH
	sideW   float32 = 232
	statusH float32 = 28
	pad     float32 = 24
)

// g 全局唯一的应用状态（UI 线程独占，帧回调与事件回调都在同一线程）。
var g *app

// debugOn 是否把画布收到的鼠标事件打到 stdout。
var debugOn bool

func main() {
	g = newApp()
	// GALLERYCPU_PPROF=127.0.0.1:6060 时开 pprof 端点，供性能剖析采样。
	if addr := os.Getenv("GALLERYCPU_PPROF"); addr != "" {
		go func() { _ = http.ListenAndServe(addr, nil) }()
	}
	// GALLERYCPU_DEBUG=1 时把画布收到的原生鼠标事件打到 stdout（调试命中用）。
	debugOn = os.Getenv("GALLERYCPU_DEBUG") != ""
	// --case <id> 直接进指定分类页（参数名与 cmd/gallery 一致）。
	if id := caseArg(); id != "" {
		if i := caseIndex(id); i >= 0 {
			g.page, g.lastPage = i, i
		}
	}
	// GALLERYCPU_PAGE=0..13 可直接进指定页（演示 / 截图用，优先级高于 --case）。
	if v := os.Getenv("GALLERYCPU_PAGE"); v != "" {
		g.page = clampI(atoiSafe(v), 0, len(navItems)-1)
		g.lastPage = g.page
	}
	// GALLERYCPU_AUTOPLAY=1 启动即开「持续动画」（性能回归测量用）。
	if os.Getenv("GALLERYCPU_AUTOPLAY") != "" {
		g.playAnim = true
	}
	ui.SetEntry(func() (ui.Options, func() *ui.Node) {
		return ui.Options{
			Title:      "galleryCPU · 纯 CPU 绘制",
			Width:      1180,
			Height:     780,
			Background: "#0a0f1c",
			// 去掉系统标题栏：标题栏 + 菜单栏由 CPU 自己画（同 cmd/gallery 的壳层）。
			NoTitleBar: true,
		}, view
	})
	ui.Main()
}

// view 每帧返回同一棵节点树：一个铺满窗口的 Surface。
// 窗口尺寸变化时同步 Surface 逻辑尺寸（Surface 不会自动跟随节点尺寸）。
func view() *ui.Node {
	w, h := ui.ViewportW(), ui.ViewportH()
	if w <= 0 || h <= 0 {
		w, h = 1180, 780
	}
	g.resize(w, h)
	// 根节点不能直接就是 Surface 节点 —— 命中测试用节点布局框，
	// 把画布包一层铺满窗口的 Column，画布节点才会拿到正确的布局框。
	node := ui.SurfaceNode(g.surf, *ui.St().W(g.w).H(g.h))
	// 无障碍：把 softui 的控件语义挂到画布节点上，A11ySnapshot 才读得到 Surface 内部。
	node.SetA11yChildren(func() []ui.A11yEntry {
		if g.soft == nil {
			return nil
		}
		return g.soft.A11yEntries()
	})
	// 直接把节点级事件桥上画布回调：节点每帧重建、回调每帧重挂（代价可忽略），
	// 比「画布未挂回调时才由绘制阶段补挂」稳定 —— 后者在每帧重建的树上会漏挂。
	node.OnClickAt = func(x, y float32) {
		if debugOn {
			fmt.Printf("[cpu] click %.0f,%.0f hits=%d\n", x, y, len(g.hits))
		}
		g.forceDraw = true
		g.wake()
		g.click(x, y)
		g.softClick(x, y)
	}
	node.OnHoverAt = func(x, y float32) {
		// 只有鼠标真的移动才重画：停在原地时画布完全静止（否则 hover 每帧回调会把 CPU 拉满）
		// 阈值放到 2px：鼠标静止时系统仍会周期性派发 hover，亚像素抖动会把 dirty 一直点亮，
		// 结果就是“鼠标停在窗口上”也永远按帧率上限重绘。
		if x-g.hoverX > 2 || g.hoverX-x > 2 || y-g.hoverY > 2 || g.hoverY-y > 2 {
			g.dirty = true
			g.wake()
		}
		g.hoverX, g.hoverY, g.hoverT = x, y, g.t
		g.hoverN++
		g.softMove(x, y)
	}
	node.OnDrag = func(x, y float32) {
		g.hoverX, g.hoverY, g.hoverT = x, y, g.t
		g.dragX, g.dragY = x, y
		g.softDrag(x, y)
		if g.scrollDrag {
			// 拖滚动条：内容区跟手（不需要整幅重绘，局部帧即可）
			g.dirty = true
			g.wake()
			return
		}
		g.forceDraw = true
		g.wake()
	}
	// 松手：结束滚动条拖动（否则滑块会一直跟着鼠标抖）。
	node.OnDragEnd = func() {
		if g.scrollDrag {
			g.scrollDrag = false
			g.dirty = true
			g.wake()
		}
	}
	// 滚轮：内容区纵向滚动（页面内容高由 pageEnd 写入 pageContentH）。
	// 同时转给 softui：表格 / 列表 / 树这些组件自己也吃滚轮。
	node.OnScroll = func(dy float32) {
		g.softWheel(dy)
		g.wheelScroll(dy)
	}
	// 键盘 / 输入法字符：走「全局字符回调」（ui.Surface 不参与节点焦点，
	// 挂在 node.OnChar 上永远等不到字），再转给 softui 的焦点输入框。
	if app := ui.Current(); app != nil {
		app.SetOnChar(func(r rune) {
			g.softInput(string(r))
			g.forceDraw = true
			g.wake()
		})
		app.SetOnTextInput(func(s string) {
			g.softInput(s)
			g.forceDraw = true
			g.wake()
		})
		// 输入法组字中：预览串画在输入框光标处（带下划线），上屏后插入正文。
		app.SetOnComposition(func(text string, caret int) {
			g.softCompose(text)
			g.forceDraw = true
			g.wake()
		})
		app.SetOnKey(func(code uint32) {
			g.softKey(code)
			g.forceDraw = true
			g.wake()
		})
	}
	// 自绘标题栏（去掉系统标题栏后）空白处按下 —— 交给系统拖动窗口。
	// 必须先确认鼠标坐标有效（否则 hover 还是 0 值会把任意点击都当成拖窗口）。
	node.OnPress = func() {
		if g.t-g.hoverT > 0.3 || g.hoverY > titleH || g.hoverX > g.w-140 {
			return
		}
		if app := ui.Current(); app != nil {
			app.BeginDragMove()
		}
	}
	return ui.Column(node).St(ui.St().GrowTo(1).BgC(g.pal().bg))
}

// navItem 左侧导航条目。
type navItem struct{ ID, Label, Glyph, Desc string }

// navItems 十四个分类页：ID / 标题 / 图标 / 描述与 cmd/gallery 的 Cases 完全一致，
// 只是全部改成 CPU 逐像素绘制。GALLERYCPU_PAGE 或 --case <id> 可直接进页。
var navItems = []navItem{
	{"basic", "基础组件", "▩", "按钮 / 输入 / 下拉框 / 多行输入 / 滑块 / 开关 / 导航 / 提示"},
	{"form", "表单与弹窗", "▦", "表单校验 / 下拉 / 日期 / 上传 / 四类弹窗 / 抽屉"},
	{"list", "列表与表格", "▤", "文件树 / 图文卡片 / 列表 / 社区帖子 / 分页 / 数据表格"},
	{"media", "媒体播放", "◉", "视频 / 音频 / 频谱 / 播放列表（CPU 界面骨架）"},
	{"layout", "布局与仪表盘", "▨", "Flex / 网格 / 换行 / 瀑布流 / 叠层 / 响应式 / 统计卡"},
	{"charts", "图表", "◐", "折线 / 面积 / 柱状 / 饼 / 环形 / 雷达 / 散点 / 仪表 / 迷你图"},
	{"anim", "组件动画", "◔", "出场动画 / 呼吸 / 漂浮 / 抖动 / 弹跳 / 粒子 / 波形"},
	{"text", "文本与富文本", "✎", "Markdown 渲染 / 富文本 / 代码高亮"},
	{"system", "系统操作", "◈", "系统信息 / 剪贴板 / 热键 / 任务栏 / 窗口特效（界面骨架）"},
	{"office", "办公文档", "▣", "Excel 表格 / Word 文档 / PDF 预览（CPU 渲染）"},
	{"icons", "图标库", "✦", "图标网格 / 任意尺寸 / 换色与线宽 / 自定义注册"},
	{"code", "代码编辑器", "⌨", "虚拟渲染 / 语法高亮 / 行号 + 小地图 / 右键菜单"},
	{"net", "网络请求", "⇅", "请求构造 / 拦截器 / 超时重试 / 响应预览（界面骨架）"},
	{"term", "伪终端", "▮", "VT/ANSI 终端：256 色 / 回看 / 选区复制 / 内置命令"},
}

// demoRow 表格行数据。
type demoRow struct {
	Name, Size, Status, Time string
	Prog                     float32
	Color                    string
}

// particle 粒子。
type particle struct{ x, y, vx, vy, r float32 }

// app 全部状态。
type app struct {
	surf *ui.Surface
	w, h float32

	page int
	t    float32
	fps  float32
	dark bool

	// 鼠标：hoverX/Y 由 OnHover / OnDrag 维护，hoverT 是最近一次收到事件的时刻，
	// 超过阈值即视为鼠标已离开（Surface 不会主动回调「离开」）。
	hoverX, hoverY float32
	hoverT         float32

	// 立即模式命中区：每帧绘制时登记，点击时倒查。
	hits         []hit
	noHit        bool      // 局部帧：命中区沿用上一整幅帧，不再重复登记
	lastInput    time.Time // 最近一次输入事件（局部失效的「安静期」判断）
	partN        int       // 诊断：本帧被声明为局部帧的累计次数
	invOK        bool      // 诊断：上一次 OnInvalidate 是否返回局部帧
	paintNow     bool      // 本帧由 OnInvalidate 放行：a.frame 不再重复限帧（否则会白擦白上传）
	invWhy       [5]int    // 诊断：OnInvalidate 各分支命中次数 [限帧,状态,安静期,body,放行]
	skipN, passN int       // 诊断：本帧被跳过 / 被放行的累计次数
	body         ui.RectF  // 最近一帧的内容区（局部失效用它当脏区）
	clicked      string
	clickT       float32
	dragID       string
	dragX        float32
	dragY        float32
	scrollY      float32
	lastPage     int

	// 纵向滚动：滚轮只改 scrollTarget，stepScroll 每帧把 scrollY 缓动过去
	// （滚轮事件密度远高于帧率，直接改 scrollY 再整幅重绘会一跳一跳）。
	scrollTarget float32
	scrollEase   bool
	// 右侧滚动条的拖动状态与最近一帧的几何（轨道 / 滑块 / 最大偏移）
	scrollDrag  bool
	scrollGrab  float32
	scrollTrack ui.RectF
	scrollThumb ui.RectF
	scrollMax   float32

	hoverN int

	// 控件状态
	vol, bri, prog             float32
	autoSave, syncOn, notifyOn bool
	chk                        [3]bool
	radioSel                   int
	seg                        int
	tab                        int
	selRow                     int
	rowHover                   int

	// 菜单：当前展开的菜单索引（-1 = 全部收起）与面板左边缘
	menu  int
	menuX float32

	toast  string
	toastT float32

	parts []particle
	wave  []float32
	line  [3][]float32
	bars  []float32
	rows  []demoRow
	pic   image.Image

	rastMS float32

	// softui 组件库页（第 7 页）的状态：soft 为懒创建的立即模式上下文。
	soft     *softui.Ctx
	status   string
	sfName   string
	sfVol    float32
	sfProg   float32
	sfScroll float32
	sfSeg    int
	sfRatio  int
	sfList   int
	sfNav    int
	sfRow    int
	sfAuto   bool
	sfRemind bool

	// 帧率控制：只有「持续动画 / 交互反馈」时才重绘，其余时间画布静止
	fpsCap    float32
	playAnim  bool
	lastDraw  float32
	prevDraw  float32
	forceDraw bool
	dirty     bool
	wasBusy   bool
	idle      bool
	idleStop  float32
	frameN    int
	stopTick  bool
}

// newApp 初始化状态与唯一的 Surface。
func newApp() *app {
	a := &app{
		w: 1180, h: 780,
		dark:     true,
		vol:      0.62,
		bri:      0.45,
		prog:     0.38,
		seg:      0,
		tab:      0,
		selRow:   2,
		rowHover: -1,
		chk:      [3]bool{true, false, true},
		radioSel: 1,
		autoSave: true,
		notifyOn: true,
		menu:     -1,
		toastT:   0,
		rastMS:   0,
		fpsCap:   12,
		sfName:   "极慧",
		sfVol:    0.62,
		sfProg:   0.62,
		sfRatio:  1,
		sfRow:    1,
		sfAuto:   true,
		sfRemind: true,
	}
	a.pic = demoImage()
	a.rows = []demoRow{
		{"galleryCPU/main.go", "18.4 KB", "通过", "刚刚", 1.00, a.pale("#28c76f")},
		{"surface_render.go", "32.1 KB", "构建中", "1 分钟前", 0.72, a.pale("#ffab2e")},
		{"chart_cpu.go", "12.7 KB", "通过", "3 分钟前", 1.00, a.pale("#28c76f")},
		{"particles.go", "8.9 KB", "待审", "8 分钟前", 0.44, a.pale("#4c8dff")},
		{"table_view.go", "21.6 KB", "通过", "12 分钟前", 1.00, a.pale("#28c76f")},
		{"theme_palette.go", "5.2 KB", "失败", "26 分钟前", 0.18, a.pale("#ff5f5f")},
	}
	a.line = [3][]float32{a.series(48, 0.0, 0.55, 0.22), a.series(48, 1.7, 0.42, 0.18), a.series(48, 3.4, 0.30, 0.14)}
	a.bars = []float32{0.42, 0.68, 0.55, 0.86, 0.61, 0.92, 0.47, 0.74}
	a.wave = make([]float32, 220)
	for i := range a.wave {
		a.wave[i] = 0.5
	}
	for i := 0; i < 90; i++ {
		ang := float64(i) * 0.7
		a.parts = append(a.parts, particle{
			x:  float32(40 + int(ang*37)%420),
			y:  float32(30 + int(ang*53)%260),
			vx: float32(math.Cos(ang)) * 26,
			vy: float32(math.Sin(ang*1.3)) * 22,
			r:  float32(1.4 + math.Abs(math.Sin(ang*2))*2.4),
		})
	}

	a.surf = ui.NewSurface("gallery-cpu", ui.SurfaceOptions{
		W: int(a.w), H: int(a.h),
		Scale:    cpuScale(),
		BG:       "#0a0f1c",
		FontSize: 13,
		// 保留上一帧：本示例会「按需重绘」，静止时不调用任何绘制，
		// 如果每帧自动清背景，画面会变成一片底色。
		Persist: true,
	})
	a.surf.Animate(true) // 逐帧重绘（粒子 / 波形 / 悬停过渡都在动）
	// 大图并行光栅：图片页 / 媒体页的大图采样按行分给多核（结果与串行逐字节一致）。
	a.surf.SetParallelRaster(true)
	// 局部失效：动画页在「无输入且持续动画」时只重画内容区。
	// 标题栏 / 侧栏 / 状态栏不在脏区里，整块跳过光栅，单帧成本按内容区面积走。
	a.surf.OnInvalidate(func(*ui.Surface, float32) (float32, float32, float32, float32, bool) {
		a.invOK = false
		// 限帧：本帧不画时声明「整幅帧」（Persist 下不擦除，a.frame 里也会 return）。
		// 阈值比 a.frame 那边宽 20ms：frame 回调在 beginFrame 之后才 a.t += dt，
		// 两处用同一个阈值会因为差一个 dt 而永远错位（局部帧一次都不会生效）。
		if capF := a.frameCap(); capF > 0 && !a.forceDraw && !a.dirty && a.t-a.lastDraw < 1/capF-0.02 {
			a.invWhy[0]++
			a.paintNow = false
			return 0, 0, 0, 0, false
		}
		// 滚动缓动：内容区（含右侧滚动条）之外一个像素都不会变，
		// 标题栏 / 侧栏 / 状态栏整块跳过光栅与上传。
		if a.scrollEase && a.dragID == "" && a.menu < 0 && a.toastT <= 0 && a.clickT <= 0 {
			if b := a.body; b.W > 1 && b.H > 1 {
				a.invWhy[4]++
				a.paintNow = true
				a.partN++
				a.invOK = true
				return b.X, b.Y, b.W, b.H, true
			}
		}
		if !a.playAnim || a.page > 2 || a.dragID != "" || a.menu >= 0 || a.toastT > 0 || a.clickT > 0 {
			a.invWhy[1]++
			return 0, 0, 0, 0, false
		}
		if time.Since(a.lastInput) < 300*time.Millisecond {
			a.invWhy[2]++
			return 0, 0, 0, 0, false // 刚有输入：hover / 按下反馈要走整幅
		}
		b := a.body
		if b.W <= 1 || b.H <= 1 {
			a.invWhy[3]++
			return 0, 0, 0, 0, false
		}
		a.invWhy[4]++
		a.paintNow = true
		a.partN++
		a.invOK = true
		return b.X, b.Y, b.W, b.H, true
	})
	a.surf.OnFrame(a.frame)
	a.surf.OnClick(func(p ui.SurfacePoint) {
		if debugOn {
			fmt.Printf("[cpu] OnClick %.0f,%.0f hits=%d\n", p.X, p.Y, len(g.hits))
		}
		a.click(p.X, p.Y)
	})
	a.surf.OnDrag(func(p ui.SurfacePoint, dx, dy float32) {
		a.hoverX, a.hoverY, a.hoverT = p.X, p.Y, a.t
		a.dragX, a.dragY = p.X, p.Y
	})
	a.surf.OnHover(func(p ui.SurfacePoint, inside bool) {
		a.hoverX, a.hoverY, a.hoverT = p.X, p.Y, a.t
		a.hoverN++
		if debugOn && a.hoverN == 1 {
			fmt.Printf("[cpu] OnHover %.0f,%.0f inside=%v\n", p.X, p.Y, inside)
		}
	})
	return a
}

// cpuScale 设备像素倍率：高 DPI 下画布用 2x 光栅（更细腻，代价 4 倍像素）。
func cpuScale() float32 {
	if ui.UIScale() > 1.25 {
		return 2
	}
	return 1
}

// resize 同步画布逻辑尺寸。
func (a *app) resize(w, h float32) {
	if w < 640 {
		w = 640
	}
	if h < 420 {
		h = 420
	}
	if int(w) == int(a.w) && int(h) == int(a.h) {
		return
	}
	a.w, a.h = w, h
	a.surf.Resize(int(w), int(h))
	a.forceDraw = true
	a.wake()
}

// frame 每帧：推进状态，按需整窗重画。
//
// 性能要点：ui.Surface 的开销全在「重画 + 上传整幅纹理」。所以这里做了自适应重绘：
//   - 有持续动画（前三个页面的进度条流动 / 粒子 / 波形）或交互反馈（hover / 拖动 / 菜单 / toast）
//     时才真正光栅，且帧率上限由 fpsCap（默认 30）控制；
//   - 其它时间直接返回，画布保持上一帧 —— 静止时 CPU 与上传都是 0。
func (a *app) frame(s *ui.Surface, dt float32) {
	if dt <= 0 || dt > 0.5 {
		dt = 1.0 / 60
	}
	a.t += dt
	a.frameN++
	if debugOn && a.frameN%120 == 0 {
		fmt.Printf("[cpu] frames=%d idle=%v anim=%v play=%v fps=%.1f\n", a.frameN, a.idle, a.surf.Animated(), a.playAnim, a.fps)
	}
	if a.stopTick {
		// 帧回调内切帧泵不安全：提交到下一轮消息循环再执行
		a.stopTick = false
		if app := ui.Current(); app != nil {
			app.Post(func() {
				if g.surf.Animated() {
					g.surf.Animate(false)
				}
			})
		}
	}
	if a.clickT > 0 {
		a.clickT -= dt
	}
	if a.toastT > 0 {
		a.toastT -= dt
	}
	if a.page != a.lastPage {
		a.lastPage = a.page
		a.scrollY = 0
		a.scrollTarget = 0
		a.scrollEase = false
		a.forceDraw = true
	}
	a.stepScroll(dt)

	// 三档开关：强制画一帧 / 持续动画 / 交互反馈（toast、按下、拖动）
	anim := a.playAnim && a.page <= 2
	if anim {
		a.update(dt)
	}
	busy := a.forceDraw || a.dirty || anim || a.scrollEase || a.toastT > 0 || a.clickT > 0 || a.dragID != ""
	if debugOn && a.frameN%120 == 0 {
		fmt.Printf("[cpu] rasts=%d invwhy=%v part=%d\n", a.surf.Rasters(), a.invWhy, a.partN)
	}
	if !busy {
		// 停下来：先画最后一帧（把「静止」状态固定下来），然后立刻停掉逐帧回调。
		// 之后再有任何输入（鼠标移动 / 点击 / 窗口尺寸变化）都会经 wake() 重新点亮。
		if !a.idle {
			a.idle = true
			a.fps = 0
			a.draw()
			// 注意：不能在这里直接 Animate(false)——该帧仍在 Surface 的 frame 回调内，
			// 切掉帧泵会让渲染循环状态不一致。只标记，由 draw() 之后的安全位置处理。
			a.stopTick = true
		}
		return
	}
	a.idle = false
	a.idleStop = 0
	if !a.surf.Animated() {
		a.surf.Animate(true)
	}
	if capF := a.frameCap(); !a.paintNow && capF > 0 && !a.forceDraw && a.t-a.lastDraw < 1/capF {
		return
	}
	a.paintNow = false
	start := a.t
	a.lastDraw = start
	a.forceDraw = false
	a.dirty = false
	a.draw()
	if a.prevDraw > 0 {
		if el := start - a.prevDraw; el > 0.0005 {
			a.fps += ((1 / el) - a.fps) * 0.25
		}
	}
	a.prevDraw = start

	if st := s.Stats(); st.LastRaster > 0 {
		ms := float32(st.LastRaster.Microseconds()) / 1000
		if a.rastMS == 0 {
			a.rastMS = ms
		} else {
			a.rastMS += (ms - a.rastMS) * 0.15
		}
	}
}

// frameCap 当前生效的帧率上限：滚动缓动期间至少放行到 60fps，
// 否则「限帧」演示档位（fpsCap）会把滚动动画切成一跳一跳。
func (a *app) frameCap() float32 {
	c := a.fpsCap
	if a.scrollEase && c > 0 && c < 60 {
		c = 60
	}
	return c
}

// stepScroll 把 scrollY 指数逼近到 scrollTarget（与帧率无关的缓动）。
// 滚轮事件只改目标值，真正移动在这里逐帧完成，所以触控板连发也不会跳帧。
func (a *app) stepScroll(dt float32) {
	if !a.scrollEase {
		return
	}
	d := a.scrollTarget - a.scrollY
	if d > -0.5 && d < 0.5 {
		a.scrollY = a.scrollTarget
		a.scrollEase = false
		a.dirty = true
		return
	}
	a.scrollY += d * (1 - float32(math.Exp(float64(-dt*22))))
	a.dirty = true
}

// update 逐帧推进模型（粒子 / 波形 / 滚动数据）。
func (a *app) update(dt float32) {
	for i := range a.parts {
		p := &a.parts[i]
		p.x += p.vx * dt
		p.y += p.vy * dt
		if p.x < 8 || p.x > 560 {
			p.vx = -p.vx
			p.x = clampF(p.x, 8, 560)
		}
		if p.y < 8 || p.y > 300 {
			p.vy = -p.vy
			p.y = clampF(p.y, 8, 300)
		}
	}
	for i := 1; i < len(a.wave); i++ {
		a.wave[i-1] = a.wave[i]
	}
	a.wave[len(a.wave)-1] = 0.5 + 0.45*float32(math.Sin(float64(a.t)*2.1)) +
		0.18*float32(math.Sin(float64(a.t)*7.3))
	for si := range a.line {
		s := a.line[si]
		copy(s, s[1:])
		s[len(s)-1] = 0.5 + 0.42*float32(math.Sin(float64(a.t)*0.9+float64(si)*1.9)) +
			0.12*float32(math.Sin(float64(a.t)*3.7+float64(si)))
	}
}

// draw 整窗绘制：标题栏 → 侧栏 → 页头 → 内容页 → 状态栏 → 浮层。
func (a *app) draw() {
	s := a.surf
	p := a.pal()
	// 局部帧（见 newApp 里的 OnInvalidate）：只有内容区会变，标题栏 / 侧栏 / 状态栏
	// 保持上一帧像素；命中区也沿用上一整幅帧的登记结果，避免重复累积。
	partial := s.Invalidating()
	a.noHit = partial
	if !partial {
		a.hits = a.hits[:0]
		s.Clear(p.bg)
		a.drawTopBar(p)
		a.drawSidebar(p)
	}
	a.body = a.drawHeader(p)
	clipped := a.body
	s.Clip(clipped, func() {
		a.pageDraw(p, clipped)
	})
	if !partial {
		a.drawStatusBar(p)
	}
	a.drawMenu(p)
	a.drawToast(p)
}

// ---------------- 标题栏 / 侧栏 / 页头 / 状态栏 ----------------

// ---------------- 自绘标题栏 + 自定义菜单栏 ----------------

// windowBtn 标题栏右侧的窗口按钮（0 最小化 / 1 最大化 / 2 关闭），全部 CPU 画。
func (a *app) windowBtn(p pal, x float32, kind int) {
	s := a.surf
	r := ui.Rect(x, 0, 44, titleH)
	hot := a.area(fmt.Sprintf("win:%d", kind), r)
	switch {
	case kind == 2 && hot:
		s.FillRect(r, "#e5484d")
	case hot:
		s.FillRect(r, mix(p.bg, p.ink, 0.10))
	}
	ic := p.inkSub
	if kind == 2 && hot {
		ic = "#ffffff"
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	switch kind {
	case 0:
		s.FillRect(ui.Rect(cx-5, cy, 10, 1.4), ic)
	case 1:
		if app := ui.Current(); app != nil && app.IsMaximized() {
			s.StrokeRect(ui.Rect(cx-6, cy-3, 8, 8), 1.2, ic)
			s.StrokeRect(ui.Rect(cx-2, cy-6, 8, 8), 1.2, ic)
		} else {
			s.StrokeRect(ui.Rect(cx-4.5, cy-4.5, 9, 9), 1.2, ic)
		}
	default:
		s.Line(cx-4.5, cy-4.5, cx+4.5, cy+4.5, 1.3, ic)
		s.Line(cx+4.5, cy-4.5, cx-4.5, cy+4.5, 1.3, ic)
	}
}

// drawTopBar 自绘标题栏 + 菜单栏：窗口没有系统标题栏（NoTitleBar），
// 移动 / 最大化 / 关闭与菜单全部由 CPU 画在同一块画布上。
func (a *app) drawTopBar(p pal) {
	s := a.surf
	s.FillRect(ui.Rect(0, 0, a.w, titleH), p.bg)
	logo := ui.Rect(12, 7, 18, 18)
	s.FillRoundRectGrad(logo, 5, ui.LinearGradient(logo.X, logo.Y, logo.X+logo.W, logo.Y+logo.H,
		ui.Stop(0, "#6366f1"), ui.Stop(1, "#8b5cf6")))
	a.textMid(logo, "C", 11, 700, "#ffffff")
	a.txt(logo.X+26, 8, "galleryCPU", 12.5, 700, p.ink)
	tw, _ := a.measure("galleryCPU", 12.5, 700)
	a.txt(logo.X+26+tw+10, 9, "整窗 CPU 光栅 · 零 GPU 顶点", 11, 400, p.muted)

	a.windowBtn(p, a.w-44*3, 0)
	a.windowBtn(p, a.w-44*2, 1)
	a.windowBtn(p, a.w-44, 2)

	// 菜单栏
	s.FillRect(ui.Rect(0, titleH, a.w, menuH), p.panel)
	s.FillRect(ui.Rect(0, topH-1, a.w, 1), p.border)
	x := float32(8)
	for i, m := range menus {
		bw, _ := a.measure(m.Label, 12.5, 400)
		w := bw + 26
		r := ui.Rect(x, titleH+5, w, menuH-11)
		hot := a.area(fmt.Sprintf("menu:%d", i), r)
		switch {
		case a.menu == i:
			s.FillRoundRect(r, 7, p.sel)
		case hot:
			s.FillRoundRect(r, 7, mix(p.panel, p.accent, 0.10))
		}
		c := p.inkSub
		if a.menu == i || hot {
			c = p.ink
		}
		a.textMid(r, m.Label, 12.5, 400, c)
		x += w + 2
	}

	// 菜单栏右侧：帧率 / 光栅耗时 / 主题切换
	tr := ui.Rect(a.w-16-92, titleH+6, 92, menuH-12)
	if a.area("theme", tr) {
		s.FillRoundRect(tr, 9, mix(p.card, p.accent, 0.16))
	} else {
		s.FillRoundRect(tr, 9, p.card)
	}
	s.StrokeRoundRect(tr, 9, 1, p.border)
	label := "浅色"
	if !a.dark {
		label = "深色"
	}
	s.FillCircle(tr.X+22, tr.Y+12, 6.5, p.warn)
	if a.dark {
		s.FillCircle(tr.X+26, tr.Y+9.5, 5.5, p.card)
	}
	a.txt(tr.X+36, tr.Y+6, label, 12, 400, p.inkSub)
	info := fmt.Sprintf("%.0f FPS · 光栅 %.2f ms", a.fps, a.rastMS)
	if a.idle {
		info = fmt.Sprintf("静止 · 光栅 %.2f ms", a.rastMS)
	}
	if a.playAnim {
		info += " · 动画开"
	} else {
		info += " · 动画关"
	}
	a.txtRight(ui.Rect(tr.X-260, titleH+12, 248, 16), info, 11.5, 400, p.muted)
}

// drawMenu 菜单下拉面板：最后绘制 → 命中区排在最后，点击时优先级最高。
func (a *app) drawMenu(p pal) {
	if a.menu < 0 || a.menu >= len(menus) {
		return
	}
	s := a.surf
	m := menus[a.menu]
	w := float32(206)
	h := float32(12)
	for range m.Items {
		h += 30
	}
	x := clampF(a.menuX, 6, maxF(6, a.w-w-6))
	y := topH - 2
	r := ui.Rect(x, y, w, h)
	s.FillRoundRect(ui.Rect(r.X+3, r.Y+r.H-4, r.W-6, 5), 2.5, fx("#000000", 0.16))
	s.FillRoundRect(r, 10, p.panel)
	s.StrokeRoundRect(r, 10, 1, p.border)
	iy := y + 8
	for i, it := range m.Items {
		ir := ui.Rect(x+6, iy, w-12, 28)
		hot := a.area(fmt.Sprintf("mi:%d:%d", a.menu, i), ir)
		if it.Sep {
			s.FillRect(ui.Rect(ir.X+6, ir.Y+13, ir.W-12, 1), p.border)
			iy += 30
			continue
		}
		if hot {
			s.FillRoundRect(ir, 7, p.sel)
		}
		c := p.ink
		if !hot {
			c = p.inkSub
		}
		a.txt(ir.X+10, ir.Y+6, it.Label, 12.5, 400, c)
		if it.Key != "" {
			a.txtRight(ui.Rect(ir.X, ir.Y+6, ir.W-10, 16), it.Key, 11, 400, p.muted)
		}
		iy += 30
	}
}

func (a *app) drawSidebar(p pal) {
	s := a.surf
	r := ui.Rect(0, topH, sideW, a.h-topH-statusH)
	s.FillRect(r, p.panel)
	s.FillRect(ui.Rect(sideW-1, topH, 1, r.H), p.border)

	// 顶部标题区（与 cmd/gallery 的侧栏同一套：渐变方块 logo + 标题 + 副标题）
	logo := ui.Rect(pad-10, topH+16, 26, 26)
	s.FillRoundRectGrad(logo, 8, ui.LinearGradient(logo.X, logo.Y, logo.X+logo.W, logo.Y+logo.H,
		ui.Stop(0, "#6366f1"), ui.Stop(1, "#8b5cf6")))
	a.textMid(logo, "C", 13, 700, "#ffffff")
	a.txt(logo.X+34, topH+15, "界面案例", 19, 700, p.ink)
	a.txt(logo.X, topH+50, fmt.Sprintf("%d 个 CPU 自绘界面 + 交互实验室", len(navItems)), 11.5, 400, p.muted)

	// 导航条目：彩色色块代替字符图标（同 gallery：避免字形缺失导致观感异常）
	dots := [...]string{"#818cf8", "#22d3ee", "#f472b6", "#34d399", "#fbbf24", "#a78bfa"}
	y := topH + 86
	// 十四项导航可能超出一屏：按可用高度自适应行高与行距（最小 26px）。
	rowH, gap := float32(36), float32(40)
	avail := a.h - statusH - 112 - (topH + 86)
	if need := float32(len(navItems)) * gap; need > avail {
		gap = avail / float32(len(navItems))
		rowH = gap - 3
		if rowH < 26 {
			rowH = 26
		}
	}
	for i, it := range navItems {
		row := ui.Rect(12, y, sideW-24, rowH)
		hot := a.area(fmt.Sprintf("nav:%d", i), row)
		act := a.page == i
		switch {
		case act:
			s.FillRoundRect(row, 9, p.sel)
			s.StrokeRoundRect(row, 9, 1, mix(p.border, p.accent, 0.45))
		case hot:
			s.FillRoundRect(row, 9, mix(p.panel, p.accent, 0.08))
		}
		s.FillRoundRect(ui.Rect(row.X+13, row.Y+15, 6, 6), 2, dots[i%len(dots)])
		c := p.inkSub
		if act {
			c = p.ink
		}
		weight := int32(400)
		if act {
			weight = 700
		}
		a.txt(row.X+29, row.Y+(rowH-16)/2, it.Label, 13, weight, c)
		y += gap
	}

	// 底部：当前页说明卡
	card := ui.Rect(12, a.h-statusH-104, sideW-24, 88)
	s.FillRoundRect(card, 12, mix(p.card, p.accent, 0.08))
	s.StrokeRoundRect(card, 12, 1, p.border)
	cur := navItems[clampI(a.page, 0, len(navItems)-1)]
	a.txt(card.X+12, card.Y+12, cur.Label, 12, 700, p.ink)
	s.Text(card.X+12, card.Y+32, cur.Desc, ui.SurfaceTextStyle{
		Font: font(11, 400), Color: p.inkSub, MaxW: card.W - 24, Ellipsis: true,
	})
	a.txt(card.X+12, card.Y+62, "整窗仅 1 个 ui.Surface", 11, 400, p.muted)
}

func (a *app) drawHeader(p pal) ui.RectF {
	s := a.surf
	x := sideW + pad
	w := a.w - sideW - pad*2
	it := navItems[clampI(a.page, 0, len(navItems)-1)]

	a.txt(x, topH+18, it.Label, 20, 700, p.ink)
	a.txt(x, topH+48, it.Desc, 12.5, 400, p.muted)

	// 右上角：分辨率徽章 + 重绘按钮（徽章排在按钮左侧，避免叠字）
	badge := fmt.Sprintf("Surface %d×%d @%.0fx", int(a.w), int(a.h), cpuScale())
	bw, _ := a.measure(badge, 11.5, 400)
	rr := ui.Rect(x+w-84, topH+20, 84, 26)
	br := ui.Rect(rr.X-12-(bw+28), topH+20, bw+28, 26)
	s.FillRoundRect(br, 8, p.card)
	s.StrokeRoundRect(br, 8, 1, p.border)
	s.FillCircle(br.X+14, br.Y+13, 3.5, p.ok)
	a.txt(br.X+24, br.Y+6, badge, 11.5, 400, p.inkSub)

	if a.area("redraw", rr) {
		s.FillRoundRect(rr, 8, mix(p.card, p.accent, 0.18))
	} else {
		s.FillRoundRect(rr, 8, p.card)
	}
	s.StrokeRoundRect(rr, 8, 1, p.border)
	a.textMid(rr, "立即重绘", 11.5, 700, p.accent)

	return ui.Rect(x, topH+82, w, a.h-statusH-20-(topH+82))
}

func (a *app) drawStatusBar(p pal) {
	s := a.surf
	y := a.h - statusH
	s.FillRect(ui.Rect(0, y, a.w, statusH), p.panel)
	s.FillRect(ui.Rect(0, y, a.w, 1), p.border)

	st := a.surf.Stats()
	lu := st.LastUpload
	left := fmt.Sprintf("ui.Surface · 光栅 %.2f ms · 第 %d 帧 · 上次上传 %.0f×%.0f · 累计 %.1f MB",
		a.rastMS, st.Frames, lu.W, lu.H, float64(st.UploadBytes)/(1024*1024))
	a.txt(pad, y+7, left, 11.5, 400, p.muted)

	tip := "点击左侧导航切换页面 · 拖动滑块 · 悬停有高亮"
	a.txtRight(ui.Rect(a.w-pad-460, y+7, 460, 16), tip, 11.5, 400, p.muted)
}

func (a *app) drawToast(p pal) {
	if a.toastT <= 0 {
		return
	}
	s := a.surf
	k := clampF(a.toastT/0.35, 0, 1)
	w := float32(260)
	r := ui.Rect((a.w-w)/2, a.h-statusH-84+8*(1-k), w, 40)
	s.FillRoundRect(ui.Rect(r.X+1, r.Y+4, r.W-2, r.H), 12, fx("#000000", 0.20))
	s.FillRoundRect(r, 12, p.ink)
	s.FillCircle(r.X+22, r.Y+20, 8, p.ok)
	s.FillRect(ui.Rect(r.X+18, r.Y+19, 8, 2), p.panel)
	s.FillRect(ui.Rect(r.X+21, r.Y+16, 2, 8), p.panel)
	a.textMid(ui.Rect(r.X+38, r.Y, r.W-50, r.H), a.toast, 12.5, 700, p.panel)
}

// ---------------- 事件派发（立即模式） ----------------

// click 点击派发：从后往前找最后一个命中的控件（后画的在上层）。
func (a *app) click(x, y float32) {
	a.hoverX, a.hoverY, a.hoverT = x, y, a.t
	if a.toastT > 0 {
		a.toastT = 0
	}
	for i := len(a.hits) - 1; i >= 0; i-- {
		if !insideRect(a.hits[i].r, x, y) {
			continue
		}
		id := a.hits[i].id
		// 菜单展开时：点面板外（除菜单按钮 / 窗口按钮 / 主题按钮）只收起菜单
		if a.menu >= 0 && !strings.HasPrefix(id, "mi:") && !strings.HasPrefix(id, "menu:") &&
			!strings.HasPrefix(id, "win:") && id != "theme" {
			a.menu = -1
			return
		}
		a.activate(id, x, y)
		return
	}
	if a.menu >= 0 {
		a.menu = -1
	}
	a.dragID = ""
	a.scrollDrag = false
}

// activate 按控件 id 执行动作。
func (a *app) activate(id string, x, y float32) {
	a.clicked, a.clickT = id, 0.12
	switch {
	case strings.HasPrefix(id, "nav:"):
		a.page = atoiSafe(strings.TrimPrefix(id, "nav:"))
	case id == "theme":
		a.dark = !a.dark
		a.applyTheme()
	case id == "theme:dark":
		a.dark = true
		a.applyTheme()
	case id == "theme:light":
		a.dark = false
		a.applyTheme()
	case id == "quit":
		if app := ui.Current(); app != nil {
			app.Close()
		}
	case id == "about":
		a.toast, a.toastT = "galleryCPU · 整窗像素都由 CPU 光栅", 2.2
	case strings.HasPrefix(id, "fps:"):
		a.fpsCap = float32(atoiSafe(strings.TrimPrefix(id, "fps:")))
		a.forceDraw = true
	case id == "anim":
		a.playAnim = !a.playAnim
		a.forceDraw = true
	case strings.HasPrefix(id, "win:"):
		if app := ui.Current(); app != nil {
			switch strings.TrimPrefix(id, "win:") {
			case "0":
				app.Minimize()
			case "1":
				app.ToggleMaximize()
			case "2":
				app.Close()
			}
		}
	case strings.HasPrefix(id, "menu:"):
		i := atoiSafe(strings.TrimPrefix(id, "menu:"))
		if a.menu == i {
			a.menu = -1
		} else {
			a.menu = i
			a.menuX = a.hitRect(id).X
		}
	case strings.HasPrefix(id, "mi:"):
		parts := strings.Split(id, ":")
		if len(parts) == 3 {
			mi, ii := atoiSafe(parts[1]), atoiSafe(parts[2])
			if mi < len(menus) && ii < len(menus[mi].Items) {
				a.menu = -1
				if act := menus[mi].Items[ii].Action; act != "" {
					a.activate(act, x, y)
				}
			}
		}
	case id == "redraw":
		a.surf.Invalidate()
		a.toast, a.toastT = "已强制整幅重新光栅 + 上传", 1.6
	case id == "save":
		a.toast, a.toastT = "已保存（提示条也是 CPU 画的）", 1.6
	case id == "ghost":
		a.toast, a.toastT = "已取消", 1.2
	case id == "danger":
		a.toast, a.toastT = "危险操作：这一下只是演示", 1.8
	case strings.HasPrefix(id, "seg:"):
		a.seg = atoiSafe(strings.TrimPrefix(id, "seg:"))
	case strings.HasPrefix(id, "tab:"):
		a.tab = atoiSafe(strings.TrimPrefix(id, "tab:"))
	case strings.HasPrefix(id, "sw:"):
		switch strings.TrimPrefix(id, "sw:") {
		case "auto":
			a.autoSave = !a.autoSave
		case "sync":
			a.syncOn = !a.syncOn
		case "notify":
			a.notifyOn = !a.notifyOn
		}
	case strings.HasPrefix(id, "chk:"):
		i := atoiSafe(strings.TrimPrefix(id, "chk:"))
		a.chk[clampI(i, 0, len(a.chk)-1)] = !a.chk[clampI(i, 0, len(a.chk)-1)]
	case strings.HasPrefix(id, "radio:"):
		a.radioSel = atoiSafe(strings.TrimPrefix(id, "radio:"))
	case id == "scroll.page":
		// 点滑块：抓住相对位置拖动；点轨道空白：翻一屏，滑块缓动跟过去。
		if insideRect(a.scrollThumb, x, y) {
			a.scrollDrag = true
			a.scrollGrab = y - a.scrollThumb.Y
			a.dragX, a.dragY = x, y
		} else if a.scrollMax > 0 {
			t := a.scrollTarget
			if y < a.scrollThumb.Y {
				t -= a.scrollTrack.H * 0.9
			} else {
				t += a.scrollTrack.H * 0.9
			}
			a.scrollTarget = clampF(t, 0, a.scrollMax)
			a.scrollEase = a.scrollTarget != a.scrollY
		}
		a.dirty = true
		a.wake()
	case strings.HasPrefix(id, "slider:"):
		a.dragID = id
		a.dragX, a.dragY = x, y
	case strings.HasPrefix(id, "row:"):
		a.selRow = atoiSafe(strings.TrimPrefix(id, "row:"))
	}
}

// mouse 当前鼠标位置（超过 150ms 没收到事件视为鼠标已离开画布）。
func (a *app) mouse() (float32, float32, bool) {
	if a.t-a.hoverT > 0.15 {
		return 0, 0, false
	}
	return a.hoverX, a.hoverY, true
}

// ---------------- 颜色 / 字体 / 文本 ----------------

// pal 当前主题配色。
type pal struct {
	bg, panel, card, border, ink, inkSub, muted string
	accent, accent2, ok, warn, danger, sel      string
}

func (a *app) pal() pal {
	if a.dark {
		return pal{
			bg: "#0a0f1c", panel: "#111a2b", card: "#17203a", border: "#243352",
			ink: "#e9eefb", inkSub: "#a8b6d2", muted: "#6d7d9c",
			accent: "#4c8dff", accent2: "#a855f7", ok: "#28c76f", warn: "#ffab2e",
			danger: "#ff5f5f", sel: fx("#4c8dff", 0.16),
		}
	}
	return pal{
		bg: "#eef2fa", panel: "#ffffff", card: "#f5f8ff", border: "#d8e2f3",
		ink: "#152238", inkSub: "#4b5c78", muted: "#8794ad",
		accent: "#2f6fed", accent2: "#8b5cf6", ok: "#12b76a", warn: "#f79009",
		danger: "#ef4444", sel: fx("#2f6fed", 0.10),
	}
}

// pale 兼容旧配色写法（表格徽章颜色来自固定色板）。
func (a *app) pale(c string) string { return c }

type fontKey struct {
	size   int32
	weight int32
}

var fontCache = map[fontKey]*text.Font{}

// font 取（并缓存）指定字号 / 字重的字体：Surface 只有「每画布一种默认字体」，
// 需要标题 / 正文 / 小字混排时按字形自带字号取字体对象。
func font(size float32, weight int32) *text.Font {
	k := fontKey{int32(math.Round(float64(size) * 4)), weight}
	if f, ok := fontCache[k]; ok {
		return f
	}
	f := text.NewFont("", size, weight, ui.UIScale())
	fontCache[k] = f
	return f
}

// txt 左对齐文本（y 为顶部）。
func (a *app) txt(x, y float32, str string, size float32, weight int32, c string) {
	a.surf.Text(x, y, str, ui.SurfaceTextStyle{Font: font(size, weight), Color: c})
}

// textMid 在矩形内水平垂直居中。
func (a *app) textMid(r ui.RectF, str string, size float32, weight int32, c string) {
	st := ui.SurfaceTextStyle{Font: font(size, weight), Color: c}
	w, h := a.surf.MeasureText(str, st)
	a.surf.Text(r.X+(r.W-w)/2, r.Y+(r.H-h)/2, str, st)
}

// textMidBox 同 textMid，但矩形更小时只居中不换行（图标用）。
func (a *app) textMidBox(r ui.RectF, str string, size float32, weight int32, c string) {
	a.textMid(r, str, size, weight, c)
}

// txtRight 右对齐文本（返回占宽）。
func (a *app) txtRight(r ui.RectF, str string, size float32, weight int32, c string) float32 {
	st := ui.SurfaceTextStyle{Font: font(size, weight), Color: c}
	w, h := a.surf.MeasureText(str, st)
	a.surf.Text(r.X+r.W-w, r.Y+(r.H-h)/2, str, st)
	return w
}

// measure 文本尺寸。
func (a *app) measure(str string, size float32, weight int32) (float32, float32) {
	return a.surf.MeasureText(str, ui.SurfaceTextStyle{Font: font(size, weight)})
}

// demoImage 生成一张程序化的演示图（径向渐变 + 棋盘格），只建一次。
func demoImage() image.Image {
	const n = 128
	m := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := float64(x)-63.5, float64(y)-63.5
			d := math.Hypot(dx, dy) / 64
			k := math.Max(0, 1-d)
			r := 30 + int(150*k)
			g := 70 + int(120*k)
			b := 190 - int(40*k)
			if (x/16+y/16)%2 == 0 {
				r += 24
				g += 12
				b += 18
			}
			m.SetNRGBA(x, y, color.NRGBA{R: clamp8(r), G: clamp8(g), B: clamp8(b), A: 255})
		}
	}
	return m
}

// ---------------- 自定义菜单（CPU 绘制） ----------------

// menuAction 菜单项；Sep=true 时画分隔线，Action 为空则不派发。
type menuAction struct {
	Label  string
	Key    string
	Sep    bool
	Action string
}

// menuDef 一个顶层菜单。
type menuDef struct {
	Label string
	Items []menuAction
}

// menus 自定义菜单栏内容：不用 ui.MenuBar，全部由 CPU 画在同一块画布上。
var menus = []menuDef{
	{"文件", []menuAction{
		{Label: "立即重绘", Key: "Ctrl+R", Action: "redraw"},
		{Sep: true},
		{Label: "退出", Key: "Alt+F4", Action: "quit"},
	}},
	{"视图", []menuAction{
		{Label: "切换深色 / 浅色", Key: "Ctrl+T", Action: "theme"},
		{Label: "深色主题", Action: "theme:dark"},
		{Label: "浅色主题", Action: "theme:light"},
		{Sep: true},
		{Label: "播放 / 暂停动画", Key: "Space", Action: "anim"},
		{Label: "帧率上限 60 FPS", Action: "fps:60"},
		{Label: "帧率上限 30 FPS", Action: "fps:30"},
		{Label: "帧率上限 15 FPS", Action: "fps:15"},
		{Label: "帧率上限 8 FPS", Action: "fps:8"},
		{Sep: true},
		{Label: "基础控件", Action: "nav:0"},
		{Label: "图表", Action: "nav:1"},
		{Label: "列表与表格", Action: "nav:4"},
	}},
	{"帮助", []menuAction{
		{Label: "关于 galleryCPU", Action: "about"},
	}},
}

// applyTheme 主题切换后同步画布背景色并整幅重绘。
func (a *app) applyTheme() {
	a.surf.SetBG(a.pal().bg)
	a.surf.Invalidate()
}

// wake 输入到来时唤醒帧回调（空闲后 Animate(false) 会彻底停帧）。
func (a *app) wake() {
	a.lastInput = time.Now()
	if !a.surf.Animated() {
		a.surf.Animate(true)
	}
}

// hitRect 取某个命中区的矩形（菜单面板定位用）。
func (a *app) hitRect(id string) ui.RectF {
	for i := len(a.hits) - 1; i >= 0; i-- {
		if a.hits[i].id == id {
			return a.hits[i].r
		}
	}
	return ui.RectF{}
}

// ---------------- 小工具 ----------------

func clampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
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

func clamp8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func atoiSafe(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return n
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// series 生成一条演示曲线（0~1）。
func (a *app) series(n int, phase, base, amp float32) []float32 {
	out := make([]float32, n)
	for i := range out {
		f := float32(i) / float32(n)
		out[i] = clampF(base+
			amp*float32(math.Sin(float64(f*6.2+phase)))+
			0.09*float32(math.Sin(float64(f*17+phase*2))), 0.02, 0.98)
	}
	return out
}

// hexRGB 解析 #rgb / #rrggbb / rgba(...) 的 RGB 分量。
func hexRGB(s string) (int, int, int) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "rgb") {
		body := s[strings.IndexByte(s, '(')+1:]
		body = strings.TrimSuffix(body, ")")
		parts := strings.Split(body, ",")
		get := func(i int) int {
			if i >= len(parts) {
				return 0
			}
			p := strings.TrimSpace(parts[i])
			p = strings.TrimSuffix(p, "%")
			n := atoiSafe(p)
			if n < 0 {
				n = 0
			}
			if n > 255 {
				n = 255
			}
			return n
		}
		return get(0), get(1), get(2)
	}
	s = strings.TrimPrefix(s, "#")
	switch len(s) {
	case 3:
		return hexVal(s[0]) * 17, hexVal(s[1]) * 17, hexVal(s[2]) * 17
	case 6, 8:
		return hexVal(s[0])*16 + hexVal(s[1]), hexVal(s[2])*16 + hexVal(s[3]), hexVal(s[4])*16 + hexVal(s[5])
	}
	return 0, 0, 0
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return 0
}

// mix 两色线性插值（t=0 取 a，t=1 取 b），结果 #rrggbb。
func mix(a, b string, t float32) string {
	ar, ag, ab := hexRGB(a)
	br, bg, bb := hexRGB(b)
	t = clampF(t, 0, 1)
	f := func(x, y int) int { return int(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return fmt.Sprintf("#%02x%02x%02x", clamp8(f(ar, br)), clamp8(f(ag, bg)), clamp8(f(ab, bb)))
}

// fx 给颜色加透明度（Surface 支持 rgba(r,g,b,a) 写法）。
func fx(c string, alpha float32) string {
	r, g, b := hexRGB(c)
	return fmt.Sprintf("rgba(%d,%d,%d,%.3f)", r, g, b, clampF(alpha, 0, 1))
}
