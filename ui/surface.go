// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 立即模式 CPU 绘制组件：业务代码每帧直接往一块 RGBA 缓冲里画，
// 光栅在 CPU 上完成，合成走与 KChart / KCanvas / KViewport3D 相同的纹理链路，
// 只把「脏矩形」增量上传到 GPU，静态画面零光栅零上传。
//
//	st := ui.NewSurface("hud", ui.SurfaceOptions{W: 320, H: 180, BG: "#0b1220"})
//	st.OnFrame(func(s *ui.Surface, dt float32) {
//	    s.Clear("#0b1220")
//	    s.Line(0, 90, 320, 90, 1, "#334155")
//	    s.FillCircle(160, 90, 30, "#4c8dff")
//	    s.Text(8, 8, "CPU 绘制", ui.SurfaceTextStyle{Color: "#e2e8f0"})
//	})
//	ui.SurfaceNode(st, ui.St().W(320).H(180))
//
// 与 ui.Canvas 的分工：Canvas 是声明式静态图形（形状不变就完全不重绘）；
// Surface 是立即模式逐帧绘制（动画 / 波形 / 可视化 / 自定义控件）。
//
// 并发约定：绘制 API 与 OnFrame 只在 UI 协程（绘制阶段）调用，与 Canvas 一致；
// 其他 goroutine 改完状态后调 App.RequestRedraw 请求重绘即可。

import (
	"image"
	"math"
	"time"

	"github.com/2252688138/Guis/internal/gpu"
	"github.com/2252688138/Guis/internal/text"
)

// RectF 逻辑像素矩形（X,Y 为左上角，W,H 为宽高）。
type RectF struct{ X, Y, W, H float32 }

// Rect 构造逻辑像素矩形。
func Rect(x, y, w, h float32) RectF { return RectF{X: x, Y: y, W: w, H: h} }

// Empty 判断矩形是否为空。
func (r RectF) Empty() bool { return r.W <= 0 || r.H <= 0 }

// SurfacePoint 绘制路径顶点（逻辑像素，y 向下）。
type SurfacePoint struct{ X, Y float32 }

// 文字对齐方式。
const (
	SurfaceAlignLeft   = 0
	SurfaceAlignCenter = 1
	SurfaceAlignRight  = 2
)

// SurfaceOptions Surface 参数（W/H 为逻辑像素，Scale 为设备像素倍率）。
type SurfaceOptions struct {
	// W, H 逻辑尺寸（默认 320×180）。
	W, H int
	// Scale 设备像素倍率（默认 1；高 DPI 可给 2 让画布更细腻）。
	Scale float32
	// BG 背景色（每帧开头用它擦除上一帧的内容）。
	BG string
	// Persist 保留上一帧像素（默认 false：每帧自动清背景）。
	Persist bool
	// Font 默认字体（空则用 App 字体缓存的 FontSize/FontWeight）。
	Font *text.Font
	// FontSize / FontWeight 默认字体字号与字重（未给 Font 时生效，默认 14 / 400）。
	FontSize   float32
	FontWeight int32
	// OnFrame 每帧绘制回调（等价于之后调 Surface.OnFrame）。
	OnFrame func(s *Surface, dt float32)
}

// SurfaceStats 绘制 / 上传统计（诊断与测试用）。
type SurfaceStats struct {
	// Rasters 真正发生光栅的帧数（无绘制调用的帧不计）。
	Rasters int
	// Frames 经过绘制管线的帧数。
	Frames int
	// Uploads 纹理上传次数（整幅 + 局部）。
	Uploads int
	// UploadBytes 累计上传字节数。
	UploadBytes int
	// LastRaster 最近一帧光栅 + 上传耗时。
	LastRaster time.Duration
	// LastUpload 最近一次上传的矩形（设备像素，W/H 为尺寸）。
	LastUpload RectF
}

// SurfaceTextStyle 文字样式。
type SurfaceTextStyle struct {
	// Font 字体（空则用 Surface 默认字体）。
	Font *text.Font
	// Color 文字颜色。
	Color string
	// MaxW 最大行宽（逻辑像素，> 0 时按此折行）。
	MaxW float32
	// LineH 行高（逻辑像素，0 = 字体行高）。
	LineH float32
	// Align 对齐方式（SurfaceAlignLeft / Center / Right）。
	Align int
	// Ellipsis 超宽时截断并加省略号（配合 MaxW 使用，单行标题场景）。
	Ellipsis bool
	// Stroke / StrokeW 文字描边颜色与宽度（逻辑像素，0 = 不描边）。
	Stroke  string
	StrokeW float32
}

// SurfaceImageOpt 图片绘制参数。
type SurfaceImageOpt struct {
	// Src 源像素矩形（源图像像素坐标，W/H 为 0 表示整图）。
	Src RectF
	// Opacity 不透明度（0 = 完全不透明，1 = 全透明）。
	Opacity float32
	// Smooth 双线性采样（默认最近邻）。
	Smooth bool
}

// SurfacePathOpt 路径绘制参数（Fill / Stroke 都为空则不画）。
type SurfacePathOpt struct {
	Fill    string
	Stroke  string
	StrokeW float32
}

// Surface 立即模式绘制面状态（由调用方长期持有）。
type Surface struct {
	key string

	w, h  int // 逻辑尺寸
	scale float32

	bg      string
	persist bool

	font       *text.Font
	fontSize   float32
	fontWeight int32

	onFrame func(s *Surface, dt float32)
	animate bool

	buf *surfaceBuf
	tex *gpu.Texture
	tw  int
	th  int

	// xf 当前仿射变换（逻辑空间，xSet=false 表示恒等），xfStack 为保存的父级变换。
	xf      surfaceXform
	xSet    bool
	xfStack []surfaceXform

	// layers 离屏图层缓存（key → 子面）。
	layers map[string]*Surface

	// dash 虚线模式（逻辑像素，空 = 实线），对之后所有描边生效。
	dash []float32

	// 交互回调与最近一帧的绘制区域（节点坐标 → 画布坐标换算用）。
	onClick                  func(SurfacePoint)
	onHover                  func(SurfacePoint, bool)
	onDrag                   func(SurfacePoint, float32, float32)
	hitFn                    func(x, y float32) bool
	viewW, viewH, padX, padY float32

	// uploaded 上一帧实际上传的脏矩形（设备像素），用于本帧擦除旧内容。
	uploaded [4]int
	upValid  bool

	// 局部失效（InvalidateRect 式能力）：业务声明下一帧只重画某块矩形时，
	// 框架把「擦除 / 裁剪 / 上传」都收敛到这块区域，区域外的像素保留上一帧，
	// 单帧光栅成本从「整幅」降到「局部面积」。
	invRect  [4]float32 // x0,y0,x1,y1（逻辑像素）
	invValid bool
	invFn    func(s *Surface, dt float32) (x, y, w, h float32, ok bool)

	partial     bool   // 本帧是否局部帧
	partialRect [4]int // 本帧局部区域（设备像素）
	clipBase    int    // 局部帧压入裁剪前的栈深度（收尾时兜底弹回）
	tailHold    bool   // 上一帧是局部帧：下一个整幅帧要整幅擦除，避免残留叠影
	skip        bool   // 本帧跳过重绘（业务侧限帧：不擦除、不上传、绘制全丢弃）
	par         bool   // 大图块按行并行光栅（SetParallelRaster）

	last  time.Time
	stats SurfaceStats

	inFrame    bool
	dt         float32
	frameStart time.Time
}

// NewSurface 创建绘制面（key 用于控件状态区分与调试定位）。
func NewSurface(key string, opt SurfaceOptions) *Surface {
	if opt.W <= 0 {
		opt.W = 320
	}
	if opt.H <= 0 {
		opt.H = 180
	}
	if opt.Scale <= 0 {
		opt.Scale = 1
	}
	if opt.FontSize <= 0 {
		opt.FontSize = 14
	}
	if opt.FontWeight == 0 {
		opt.FontWeight = 400
	}
	s := &Surface{
		key:        key,
		w:          opt.W,
		h:          opt.H,
		scale:      opt.Scale,
		bg:         opt.BG,
		persist:    opt.Persist,
		font:       opt.Font,
		fontSize:   opt.FontSize,
		fontWeight: opt.FontWeight,
		onFrame:    opt.OnFrame,
	}
	s.ensure()
	return s
}

// ensure 按当前尺寸准备像素缓冲。
func (s *Surface) ensure() {
	dw, dh := s.deviceSize()
	if s.buf == nil || s.buf.w != dw || s.buf.h != dh {
		s.buf = newSurfaceBuf(dw, dh)
		s.buf.par = s.par
		s.upValid = false
	}
}

// deviceSize 设备像素尺寸。
func (s *Surface) deviceSize() (int, int) {
	w := int(math.Round(float64(float32(s.w) * s.scale)))
	h := int(math.Round(float64(float32(s.h) * s.scale)))
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	return w, h
}

// Key 控件标识。
func (s *Surface) Key() string { return s.key }

// Size 逻辑尺寸。
func (s *Surface) Size() (w, h int) { return s.w, s.h }

// DeviceSize 设备像素尺寸。
func (s *Surface) DeviceSize() (w, h int) { return s.deviceSize() }

// Scale 设备像素倍率。
func (s *Surface) Scale() float32 { return s.scale }

// SetParallelRaster 开关「大图块按行并行光栅」（默认关闭）。
//
// 只作用于大图像（像素面积 ≥ 96×96 且行数 ≥ 24）的逐像素采样：按行切给多个
// goroutine，每行只写自己的像素行，像素结果与串行完全一致（有回归测试逐字节比对）。
// 小图、文字、矢量图元不走这条路；绘制调用顺序不变，不影响叠层语义。
//
// 软链式立即模式库（softui 等）的回调状态更新与它无关：并行只发生在单个图元的像素循环里。
func (s *Surface) SetParallelRaster(on bool) *Surface {
	s.par = on
	if s.buf != nil {
		s.buf.par = on
	}
	return s
}

// ParallelRaster 并行光栅是否开启。
func (s *Surface) ParallelRaster() bool { return s.par }

// Resize 改逻辑尺寸（下一帧重建缓冲）。
func (s *Surface) Resize(w, h int) {
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	if s.w == w && s.h == h {
		return
	}
	s.w, s.h = w, h
	s.ensure()
	s.upValid = false
	s.invValid, s.tailHold = false, false
	s.buf.markAll()
}

// SetScale 改设备像素倍率（下一帧重建缓冲）。
func (s *Surface) SetScale(sc float32) {
	if sc <= 0 || sc == s.scale {
		return
	}
	s.scale = sc
	s.ensure()
	s.upValid = false
	s.invValid, s.tailHold = false, false
	s.buf.markAll()
}

// SetBG 改背景色（下一帧整幅重绘）。
func (s *Surface) SetBG(color string) {
	s.bg = color
	if s.buf != nil {
		s.buf.markAll()
	}
}

// SetFont 设默认字体。
func (s *Surface) SetFont(f *text.Font) { s.font = f }

// Font 返回默认字体（可能是 nil，绘制阶段会自动取 App 字体）。
func (s *Surface) Font() *text.Font { return s.font }

// ---------- 局部失效（InvalidateRect 式） ----------

// InvalidateRect 声明「下一帧只需要重画这块矩形」（逻辑像素，右/下开区间）。
//
// 框架会把下一帧的背景擦除、绘制裁剪与纹理上传都收敛到这块区域，区域外的像素
// 保持上一帧内容：动画只改一小块时，单帧光栅成本从整幅面积降到这块面积。
// 同一次帧间隔内多次调用取并集；w / h <= 0 视为无效调用。
//
// 用法：在 OnFrame 里绘制时调用它，声明的是「下一次」帧的脏区（本帧裁剪已经设定）。
// 想在帧开始前就决定脏区，用 OnInvalidate。
func (s *Surface) InvalidateRect(x, y, w, h float32) *Surface {
	if w < 0 {
		x, w = x+w, -w
	}
	if h < 0 {
		y, h = y+h, -h
	}
	if w <= 0 || h <= 0 {
		return s
	}
	x1, y1 := x+w, y+h
	if s.invValid {
		if x < s.invRect[0] {
			s.invRect[0] = x
		}
		if y < s.invRect[1] {
			s.invRect[1] = y
		}
		if x1 > s.invRect[2] {
			s.invRect[2] = x1
		}
		if y1 > s.invRect[3] {
			s.invRect[3] = y1
		}
		return s
	}
	s.invRect = [4]float32{x, y, x1, y1}
	s.invValid = true
	return s
}

// InvalidateAll 取消局部失效：下一帧整幅重画（默认行为）。
func (s *Surface) InvalidateAll() *Surface {
	s.invValid = false
	return s
}

// OnInvalidate 设置「帧前询问脏区」的回调：框架在每帧开始（擦除 / 裁剪之前）调用，
// 返回 ok=true 时该帧按局部帧处理，只有这块逻辑矩形会被擦除、绘制与上传。
//
// 与 InvalidateRect 的分工：动画状态（粒子位置、波形游标）已经能算出「本帧会改动
// 哪块区域」时用 OnInvalidate，省掉「上一帧末尾才登记」的时序心智负担。
func (s *Surface) OnInvalidate(fn func(s *Surface, dt float32) (x, y, w, h float32, ok bool)) *Surface {
	s.invFn = fn
	return s
}

// Invalidating 当前帧是否为局部帧（绘制中可以查询，用于跳过必然被裁掉的绘制）。
func (s *Surface) Invalidating() bool { return s.partial }

// InvalidateRegion 返回本帧局部区域的逻辑矩形（整幅帧返回 false）。
func (s *Surface) InvalidateRegion() (x, y, w, h float32, ok bool) {
	if !s.partial || s.buf == nil || s.scale <= 0 {
		return 0, 0, 0, 0, false
	}
	sc := s.scale
	x0, y0, x1, y1 := s.devRect()
	return float32(x0) / sc, float32(y0) / sc, float32(x1-x0) / sc, float32(y1-y0) / sc, true
}

// devRect 本帧局部区域的设备像素矩形（partial=false 时为零值）。
func (s *Surface) devRect() (x0, y0, x1, y1 int) {
	return s.partialRect[0], s.partialRect[1], s.partialRect[2], s.partialRect[3]
}

// takeInvalidate 取本帧局部区域（设备像素）。ok=false 表示整幅帧。
func (s *Surface) takeInvalidate(dt float32) (r [4]int, ok bool) {
	if s.invFn != nil {
		if x, y, w, h, k := s.invFn(s, dt); k {
			s.InvalidateRect(x, y, w, h)
		}
	}
	if !s.invValid || s.buf == nil {
		s.invValid = false
		return r, false
	}
	s.invValid = false
	sc := s.scale
	if sc <= 0 {
		sc = 1
	}
	// 向外取整：抗锯齿边缘（0.5px 覆盖带）不会被裁掉。
	x0 := int(math.Floor(float64(s.invRect[0] * sc)))
	y0 := int(math.Floor(float64(s.invRect[1] * sc)))
	x1 := int(math.Ceil(float64(s.invRect[2] * sc)))
	y1 := int(math.Ceil(float64(s.invRect[3] * sc)))
	// 完全在画布外：视为空脏区（裁剪成零面积，不上传、不绘制）。
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > s.buf.w {
		x1 = s.buf.w
	}
	if y1 > s.buf.h {
		y1 = s.buf.h
	}
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	return [4]int{x0, y0, x1, y1}, true
}

// SkipFrame 在 OnInvalidate 里调用，表示「本帧不重绘」：不擦除背景、不上传纹理，
// 帧回调里的绘制全部被丢弃（脏区为空）。
//
// 用于业务侧限帧：帧泵按屏幕刷新率回调，但业务只想每秒画 N 次时，其余帧调它即可，
// 否则「局部帧擦除 + 上传脏区」会以刷新率重复发生，白烧 CPU 与带宽。
func (s *Surface) SkipFrame() { s.skip = true }

// Animate 开启逐帧重绘（动画用的高速帧泵），返回自身便于链式调用。
func (s *Surface) Animate(on bool) *Surface { s.animate = on; return s }

// Animated 是否开启逐帧重绘。
func (s *Surface) Animated() bool { return s.animate }

// OnFrame 设置每帧绘制回调，返回自身便于链式调用。
func (s *Surface) OnFrame(fn func(s *Surface, dt float32)) *Surface { s.onFrame = fn; return s }

// needFrame 是否需要跑一次帧回调：逐帧动画、还没建纹理、或存在未上传的脏区。
func (s *Surface) needFrame() bool {
	if s == nil || s.animate || s.tex == nil || s.buf == nil {
		return true
	}
	_, _, _, _, ok := s.buf.dirtyArea()
	return ok
}

// Invalidate 强制下一帧整幅重新上传（外部直接改过 Pixels() 时用）。
func (s *Surface) Invalidate() {
	s.ensure()
	s.buf.markAll()
}

// Pixels 直通道 RGBA 像素（设备像素，长度 w*h*4）。直接改写后需调 Invalidate。
func (s *Surface) Pixels() []byte {
	if s.buf == nil {
		return nil
	}
	return s.buf.pix
}

// Dirty 当前待上传的脏矩形（逻辑像素，空矩形表示无脏区）。
func (s *Surface) Dirty() RectF {
	x0, y0, x1, y1, ok := s.buf.dirtyArea()
	if !ok || s.scale <= 0 {
		return RectF{}
	}
	inv := 1 / s.scale
	return RectF{X: float32(x0) * inv, Y: float32(y0) * inv, W: float32(x1-x0) * inv, H: float32(y1-y0) * inv}
}

// Stats 绘制 / 上传统计。
func (s *Surface) Stats() SurfaceStats { return s.stats }

// Frames 经过绘制管线的帧数。
func (s *Surface) Frames() int { return s.stats.Frames }

// Rasters 真正光栅过的帧数。
func (s *Surface) Rasters() int { return s.stats.Rasters }

// ---------- 绘制 API（逻辑像素坐标） ----------

// shadePaint 解析颜色字符串；当前有渐变画笔时返回占位不透明色（真正的颜色由
// 画笔按像素位置决定），这样传空颜色的渐变辅助方法不会被「A<=0 早退」吃掉。
func (s *Surface) shadePaint(color string) gpu.Paint {
	p := parseColor(color)
	if s.buf != nil && s.buf.shade != nil && p.A <= 0 {
		return surfaceGradBase
	}
	return p
}

// Clear 用颜色覆盖整块画布（忽略裁剪）。颜色与背景相同时不做事：
// 每帧开头的擦除已经保证背景区正确，这样「Clear(BG) + 局部绘制」的常见写法
// 不会把脏区放大成整幅，增量上传才真正生效。
func (s *Surface) Clear(color string) {
	s.ensure()
	p := parseColor(color)
	if s.partial {
		// 局部帧：只有本帧脏区需要清（区域外保持上一帧，清整幅会毁掉局部收益）。
		if p != parseColor(s.bg) {
			s.buf.fillRegion(s.partialRect, p)
		}
		return
	}
	if !s.persist && p == parseColor(s.bg) {
		return
	}
	s.buf.clearWhole(p)
}

// FillRect 实心矩形。
func (s *Surface) FillRect(r RectF, color string) {
	s.ensure()
	s.rectX(r, 0, 0, s.shadePaint(color), false)
}

// StrokeRect 矩形描边（沿矩形中心线，向内向外各一半）。
func (s *Surface) StrokeRect(r RectF, width float32, color string) {
	s.ensure()
	s.rectX(r, 0, width, s.shadePaint(color), true)
}

// FillRoundRect 圆角矩形填充。
func (s *Surface) FillRoundRect(r RectF, radius float32, color string) {
	s.ensure()
	s.rectX(r, radius, 0, s.shadePaint(color), false)
}

// StrokeRoundRect 圆角矩形描边。
func (s *Surface) StrokeRoundRect(r RectF, radius, width float32, color string) {
	s.ensure()
	s.rectX(r, radius, width, s.shadePaint(color), true)
}

// RoundRect 圆角矩形（先填充后描边，fill/stroke 为空则跳过）。
func (s *Surface) RoundRect(r RectF, radius, width float32, fill, stroke string) {
	if fill != "" {
		s.FillRoundRect(r, radius, fill)
	}
	if stroke != "" && width > 0 {
		s.StrokeRoundRect(r, radius, width, stroke)
	}
}

// Line 线段（width 为线宽，圆头）。
func (s *Surface) Line(x0, y0, x1, y1, width float32, color string) {
	s.ensure()
	s.lineX(x0, y0, x1, y1, width, s.shadePaint(color))
}

// Polyline 折线。
func (s *Surface) Polyline(pts []SurfacePoint, width float32, color string) {
	s.ensure()
	if len(pts) < 2 {
		return
	}
	p := s.devPoints(pts)
	s.buf.strokePoly(p, s.dw(width), false, s.shadePaint(color))
}

// FillPolygon 实心多边形。
func (s *Surface) FillPolygon(pts []SurfacePoint, color string) {
	s.ensure()
	if len(pts) < 3 {
		return
	}
	s.buf.fillPoly(s.devPoints(pts), s.shadePaint(color))
}

// FillCircle 实心圆。
func (s *Surface) FillCircle(cx, cy, r float32, color string) {
	s.ensure()
	s.circleX(cx, cy, r, 0, s.shadePaint(color), false)
}

// StrokeCircle 圆形描边（半径按中心线计）。
func (s *Surface) StrokeCircle(cx, cy, r, width float32, color string) {
	s.ensure()
	s.circleX(cx, cy, r, width, s.shadePaint(color), true)
}

// Circle 圆（先填充后描边，fill/stroke 为空则跳过）。
func (s *Surface) Circle(cx, cy, r, width float32, fill, stroke string) {
	if fill != "" {
		s.FillCircle(cx, cy, r, fill)
	}
	if stroke != "" && width > 0 {
		s.StrokeCircle(cx, cy, r, width, stroke)
	}
}

// Ring 圆环（r 为半径，width 为环宽）。
func (s *Surface) Ring(cx, cy, r, width float32, color string) {
	s.ensure()
	s.circleX(cx, cy, r, width, s.shadePaint(color), true)
}

// Arc 圆弧（角度为弧度，0 指向右侧、顺时针增长）。
func (s *Surface) Arc(cx, cy, r, width, a0, a1 float32, color string) {
	s.ensure()
	sweep := a1 - a0
	if sweep < 0 {
		sweep += 2 * math.Pi
	}
	s.arcX(cx, cy, r, width, a0, sweep, s.shadePaint(color))
}

// Clip 在矩形裁剪区内执行 fn（支持嵌套）。
func (s *Surface) Clip(r RectF, fn func()) {
	s.ensure()
	s.buf.pushClip(surfaceClip{s.dx(r.X), s.dy(r.Y), s.dx(r.X + r.W), s.dy(r.Y + r.H)})
	defer s.buf.popClip()
	fn()
}

// Image 把 src 画到 dst（逻辑像素矩形）。
func (s *Surface) Image(src image.Image, dst RectF, opt SurfaceImageOpt) {
	s.ensure()
	if src == nil || dst.Empty() {
		return
	}
	op := 1 - opt.Opacity
	if op <= 0 {
		return
	}
	if op > 1 {
		op = 1
	}
	if s.imageX(src, dst, opt, op) {
		return
	}
	srcRect := surfaceClip{}
	if !opt.Src.Empty() {
		srcRect = surfaceClip{opt.Src.X, opt.Src.Y, opt.Src.X + opt.Src.W, opt.Src.Y + opt.Src.H}
	}
	s.buf.drawImage(src, surfaceClip{s.dx(dst.X), s.dy(dst.Y), s.dx(dst.X + dst.W), s.dy(dst.Y + dst.H)}, srcRect, op, opt.Smooth)
}

// Text 在 (x, y)（第一行左上角）绘制文字；支持 \n 换行与 MaxW 折行。
func (s *Surface) Text(x, y float32, str string, st SurfaceTextStyle) {
	s.ensure()
	if str == "" {
		return
	}
	f := st.Font
	if f == nil {
		f = s.font
	}
	if f == nil {
		return
	}
	p := s.shadePaint(st.Color)
	if p.A <= 0 {
		p = gpu.Paint{R: 1, G: 1, B: 1, A: 1}
	}
	maxW := s.dw(st.MaxW)
	lineH := s.dw(st.LineH)
	anchor := s.mapPt(x, y)
	if st.StrokeW > 0 && st.Stroke != "" {
		if sp := s.shadePaint(st.Stroke); sp.A > 0 {
			off := s.dw(st.StrokeW)
			if off < 0.75 {
				off = 0.75
			}
			for _, d := range surfaceStrokeOffsets {
				s.buf.text(anchor.X+d[0]*off, anchor.Y+d[1]*off, str, f, sp, maxW, lineH, st.Align, st.Ellipsis)
			}
		}
	}
	s.buf.text(anchor.X, anchor.Y, str, f, p, maxW, lineH, st.Align, st.Ellipsis)
}

// Path 用回调描述路径并绘制（Fill / Stroke 都为空则不画）。
func (s *Surface) Path(fn func(p *SurfacePath), opt SurfacePathOpt) {
	if fn == nil {
		return
	}
	s.ensure()
	p := &SurfacePath{}
	fn(p)
	subs := s.devPath(p)
	fill := s.shadePaint(opt.Fill)
	if fill.A > 0 {
		s.buf.fillPaths(subs, fill)
	}
	if c := s.shadePaint(opt.Stroke); c.A > 0 && opt.StrokeW > 0 {
		for _, sp := range subs {
			s.dashPolylinesDev(sp, true, s.dw(opt.StrokeW), c)
		}
	}
}

// ---------- 内部坐标换算 ----------

func (s *Surface) dx(v float32) float32 { return v * s.scale }
func (s *Surface) dy(v float32) float32 { return v * s.scale }
func (s *Surface) dw(v float32) float32 { return v * s.scale }

// devPoints 顶点换算到设备像素（含当前仿射变换）。
func (s *Surface) devPoints(pts []SurfacePoint) []SurfacePoint {
	out := make([]SurfacePoint, len(pts))
	for i, p := range pts {
		out[i] = s.mapPt(p.X, p.Y)
	}
	return out
}

// devPath 路径子路径换算到设备像素。
func (s *Surface) devPath(p *SurfacePath) [][]SurfacePoint {
	out := make([][]SurfacePoint, 0, len(p.subs))
	for _, sp := range p.subs {
		if len(sp) < 2 {
			continue
		}
		out = append(out, s.devPoints(sp))
	}
	return out
}

// ---------- 帧驱动（绘制阶段调用） ----------

// BeginFrame 手动开启一帧：清脏区并擦除上一帧内容（配合 EndFrame 使用）。
// 手动帧与 OnFrame 自动帧互斥：paint 发现已经手动开启就不会再自动跑一帧。
func (s *Surface) BeginFrame() { s.beginFrame() }

// EndFrame 手动结束一帧：记录本帧改动区域（下一帧按它擦除）。
func (s *Surface) EndFrame() { s.endFrame() }

// beginFrame 准备一帧：算 dt、擦除上一帧内容、清脏区。
//
// 有局部失效（OnInvalidate / InvalidateRect）时只擦这块区域，并把裁剪压到这块上，
// 业务仍旧按整幅逻辑绘制 —— 区域外的像素与图元都不产生光栅成本。
func (s *Surface) beginFrame() {
	if s.inFrame {
		return
	}
	s.ensure()
	dt := float32(1) / 60
	now := time.Now()
	if !s.last.IsZero() {
		if d := now.Sub(s.last).Seconds(); d > 0 && d < 0.5 {
			dt = float32(d)
		}
	}
	s.last = now
	s.dt = dt
	s.frameStart = now
	s.buf.clearDirty()
	bg := parseColor(s.bg)
	r, ok := s.takeInvalidate(dt)
	if s.skip {
		// 业务侧限帧：本帧零成本 —— 不擦除、裁剪成空、不上传。
		s.skip = false
		s.clipBase = len(s.buf.stack)
		s.buf.pushClip(surfaceClip{})
		s.partialRect = [4]int{}
		s.partial = true
		s.upValid = false
		s.tailHold = false
		s.inFrame = true
		return
	}
	if ok {
		// 局部帧：只擦这块（覆盖语义，不看裁剪），然后把裁剪收敛到这块。
		s.buf.fillRegion(r, bg)
		s.clipBase = len(s.buf.stack)
		s.buf.pushClip(surfaceClip{float32(r[0]), float32(r[1]), float32(r[2]), float32(r[3])})
		s.partialRect = r
		s.partial = true
		// 上一帧整幅的 uploaded 区域不再整块擦除：那块里绝大部分是静止内容。
		s.upValid = false
	} else {
		s.partial = false
		s.partialRect = [4]int{}
		if !s.persist && (s.upValid || s.tailHold) {
			if s.tailHold {
				// 上一次是局部帧：整幅擦一遍，避免半透明叠影逐帧累积。
				s.buf.eraseRegion([4]int{0, 0, s.buf.w, s.buf.h}, bg)
			} else {
				s.buf.eraseRegion(s.uploaded, bg)
			}
		}
		s.upValid = false
		s.tailHold = false
	}
	s.inFrame = true
}

// endFrame 收尾一帧。
func (s *Surface) endFrame() {
	if !s.inFrame {
		return
	}
	s.inFrame = false
	if s.partial {
		// 收回局部帧压入的裁剪；业务若漏了 Pop 也在这里兜底收敛到压入前深度。
		for len(s.buf.stack) > s.clipBase {
			s.buf.popClip()
		}
		s.partial = false
		// 跳过帧（零面积）不需要下一个整幅帧整幅擦除。
		if w, h := s.partialRect[2]-s.partialRect[0], s.partialRect[3]-s.partialRect[1]; w > 0 && h > 0 {
			s.tailHold = true
		}
	}
	if x0, y0, x1, y1, ok := s.buf.dirtyArea(); ok {
		s.stats.Rasters++
		// 只在真正光栅了东西的帧上记录耗时，否则 idle 帧会把统计拉低
		s.stats.LastRaster = time.Since(s.frameStart)
		// 记录本帧真正改动的区域：下一帧开头按它擦回背景（增量上传的关键）。
		s.uploaded = [4]int{x0, y0, x1, y1}
		s.upValid = true
	}
	s.stats.Frames++
}

// frame 跑一帧绘制（paint 与测试共用）。
func (s *Surface) frame() {
	if s.inFrame {
		return // 业务已手动开帧，由 EndFrame 收尾
	}
	s.beginFrame()
	if s.onFrame != nil {
		s.onFrame(s, s.dt)
	}
	s.endFrame()
}

// SurfaceNode 把绘制面包装成节点（style 可选，显式宽高优先于画布尺寸）。
func SurfaceNode(s *Surface, style ...Style) *Node {
	if s == nil {
		s = NewSurface("", SurfaceOptions{})
	}
	n := &Node{Kind: KSurface, Key: s.key, Surface: s}
	if len(style) > 0 {
		n.Style = style[0]
	}
	if n.Style.Opacity <= 0 {
		n.Style.Opacity = 1
	}
	if n.Style.Width <= 0 {
		n.Style.Width = float32(s.w)
	}
	if n.Style.Height <= 0 {
		n.Style.Height = float32(s.h)
	}
	return n
}

// ---------- 路径 ----------

// SurfacePath 路径构造器（逻辑像素）：MoveTo 开启新子路径，曲线自动展平。
type SurfacePath struct {
	subs [][]SurfacePoint
	cur  []SurfacePoint
}

// MoveTo 开始一条新子路径。
func (p *SurfacePath) MoveTo(x, y float32) {
	p.flush()
	p.cur = append(p.cur, SurfacePoint{x, y})
}

// LineTo 直线到。
func (p *SurfacePath) LineTo(x, y float32) {
	if len(p.cur) == 0 {
		p.cur = append(p.cur, SurfacePoint{x, y})
		return
	}
	p.cur = append(p.cur, SurfacePoint{x, y})
}

// QuadTo 二次贝塞尔（cx,cy 控制点，x,y 终点）。
func (p *SurfacePath) QuadTo(cx, cy, x, y float32) {
	if len(p.cur) == 0 {
		p.cur = append(p.cur, SurfacePoint{cx, cy})
	}
	p0 := p.cur[len(p.cur)-1]
	const n = 12
	for i := 1; i <= n; i++ {
		t := float32(i) / n
		u := 1 - t
		p.cur = append(p.cur, SurfacePoint{
			X: u*u*p0.X + 2*u*t*cx + t*t*x,
			Y: u*u*p0.Y + 2*u*t*cy + t*t*y,
		})
	}
}

// CubicTo 三次贝塞尔。
func (p *SurfacePath) CubicTo(c1x, c1y, c2x, c2y, x, y float32) {
	if len(p.cur) == 0 {
		p.cur = append(p.cur, SurfacePoint{c1x, c1y})
	}
	p0 := p.cur[len(p.cur)-1]
	const n = 16
	for i := 1; i <= n; i++ {
		t := float32(i) / n
		u := 1 - t
		p.cur = append(p.cur, SurfacePoint{
			X: u*u*u*p0.X + 3*u*u*t*c1x + 3*u*t*t*c2x + t*t*t*x,
			Y: u*u*u*p0.Y + 3*u*u*t*c1y + 3*u*t*t*c2y + t*t*t*y,
		})
	}
}

// Close 闭合当前子路径。
func (p *SurfacePath) Close() {
	if len(p.cur) > 1 {
		p.cur = append(p.cur, p.cur[0])
	}
	p.flush()
}

// flush 把当前子路径收进结果。
func (p *SurfacePath) flush() {
	if len(p.cur) >= 2 {
		p.subs = append(p.subs, p.cur)
	}
	p.cur = nil
}
