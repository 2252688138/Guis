// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"strconv"

	"github.com/2252688138/Guis/internal/geom"
	"github.com/2252688138/Guis/internal/gpu"
)

// Chart3DKind 3D 图表类型。
type Chart3DKind uint8

const (
	// Chart3DBars 3D 柱状：矩阵每个格子一根柱子，柱高 = 值。
	Chart3DBars Chart3DKind = iota
	// Chart3DSurface 3D 曲面：矩阵抬升成网格面片，按高度着色。
	Chart3DSurface
	// Chart3DScatter 3D 散点：每个值一个空间点，点在行平面上的位置 + 高度表示值。
	Chart3DScatter
	// Chart3DLine 3D 折线：每个系列在各自的行平面上连成一条空间折线。
	Chart3DLine
)

// chart3DPalette 3D 图表兜底配色（系列没给 Color、也没配 Palette 时按序取）。
var chart3DPalette = []string{
	"#4c8dff", "#28c76f", "#ff9f43", "#ea5455",
	"#a66cff", "#00cfe8", "#ffd166", "#7a8699",
}

// Chart3D 3D 图表的数据与配置，由业务持有（与 Chart / Player 一样不要每帧新建）。
//
// 数据组织：默认「一行一个系列」——Series[r].Values[col] 是第 r 行第 col 列的值；
// 也可以显式给 Rows/Cols 让 Series[0].Values 按行优先铺满矩阵。行名取 Series.Name，
// 列名取 Labels。值全部映射到 [0,1] 的柱高 / 抬升高度，零值不画。
//
//	c3 := ui.NewChart3D(ui.Chart3DBars, []string{"Q1", "Q2", "Q3"}, ui.Series{
//	    Name: "North", Values: []float64{12, 20, 9}, Color: "#4c8dff",
//	    ...
//	})
//	c3.Interactive = true // 拖动旋转 + 滚轮缩放
//	ui.Chart3DView("sales3d", c3)
//
// 性能：与 Chart 相同——按「数据指纹 + 视角 + 尺寸」缓存一张 RGBA 纹理，
// 数据与视角不变时每帧只有 1 个 draw call，零 CPU 光栅化。
type Chart3D struct {
	Kind Chart3DKind

	// Series 数据源：默认每行一个系列（Name 行名 / Values 各列值 / Color 基色）。
	Series []Series
	// Labels 列标签（X 轴）；列数不足时用序号兜底。
	Labels []string
	// Rows/Cols 显式矩阵维度（都 > 0 时 Series[0].Values 视为行优先矩阵）。
	Rows, Cols int

	Title string
	Unit  string

	// Yaw/Pitch 初始视角（度）：Yaw 绕竖直轴旋转，Pitch 为俯仰角。0 值用默认（-38 / 26）。
	Yaw, Pitch float32
	// Zoom 缩放倍率（>1 拉近），0 用 1。
	Zoom float32
	// BarGap 柱间隙比例（0~0.6，仅 Chart3DBars），0 用 0.18。
	BarGap float32

	ShowGrid   bool
	ShowAxis   bool
	ShowLegend bool

	// Palette 兜底配色（系列没给 Color 时按序取）。
	Palette []string
	// BG 画布底色（留空则透明，跟随节点背景）。
	BG string

	// Interactive 允许拖动旋转 / 滚轮缩放 / 点击拾取。
	Interactive bool
	// OnPick 点击数据元素回调：row 系列（行）下标，col 列下标。
	OnPick func(row, col int)

	// 运行态视角（Interactive 拖动时变化，不污染 Yaw/Pitch/Zoom）。
	yaw, pitch, zoom float32

	cache chart3dCache
}

// chart3dCache 纹理与几何缓存（Chart3D 内部使用，外部不要读写）。
type chart3dCache struct {
	tex  *gpu.Texture
	key  uint64
	w, h int

	viewInit  bool
	anchors   []c3anchor
	anchorsOK bool

	dragX, dragY float32
	dragging     bool
}

// c3anchor 一个数据元素在节点内的屏幕锚点（逻辑像素，相对节点左上角），供拾取用。
type c3anchor struct {
	x, y     float32
	row, col int
}

// NewChart3D 创建 3D 图表（默认开网格 / 轴 / 图例）。
func NewChart3D(kind Chart3DKind, labels []string, series ...Series) *Chart3D {
	return &Chart3D{
		Kind:       kind,
		Labels:     labels,
		Series:     series,
		ShowGrid:   true,
		ShowAxis:   true,
		ShowLegend: true,
	}
}

// Chart3DView 构造 3D 图表节点（默认高 320，宽随内容，可用 Style 覆盖）。
func Chart3DView(key string, c *Chart3D) *Node {
	n := &Node{Kind: KChart3D, Key: key, Chart3D: c, Style: Style{Opacity: 1}}
	n.Style.Height = 320
	if c == nil {
		return n
	}
	n.OnDrag = func(x, y float32) {
		if !c.Interactive {
			return
		}
		if !c.cache.dragging {
			// 按下后的第一次拖动只记起点，避免视角瞬间跳一下
			c.cache.dragging = true
			c.cache.dragX, c.cache.dragY = x, y
			return
		}
		dx, dy := x-c.cache.dragX, y-c.cache.dragY
		c.cache.dragX, c.cache.dragY = x, y
		c.yaw = c3wrapAngle(c.yaw + dx*0.5)
		c.pitch += dy * 0.42
		if c.pitch > 85 {
			c.pitch = 85
		}
		if c.pitch < -85 {
			c.pitch = -85
		}
	}
	n.OnDragEnd = func() { c.cache.dragging = false }
	n.OnScroll = func(dy float32) {
		if !c.Interactive {
			return
		}
		c.zoom *= 1 + dy*0.0018
		if c.zoom < 0.4 {
			c.zoom = 0.4
		}
		if c.zoom > 4 {
			c.zoom = 4
		}
	}
	n.OnClickAt = func(x, y float32) {
		if !c.Interactive || c.OnPick == nil || !c.cache.anchorsOK {
			return
		}
		if row, col, ok := c.pickAt(x, y); ok {
			c.OnPick(row, col)
		}
	}
	return n
}

// Bar3DChart 3D 柱状图。
func Bar3DChart(key string, labels []string, series ...Series) *Node {
	return Chart3DView(key, NewChart3D(Chart3DBars, labels, series...))
}

// Surface3DChart 3D 曲面图。
func Surface3DChart(key string, labels []string, series ...Series) *Node {
	return Chart3DView(key, NewChart3D(Chart3DSurface, labels, series...))
}

// Scatter3DChart 3D 散点图。
func Scatter3DChart(key string, labels []string, series ...Series) *Node {
	return Chart3DView(key, NewChart3D(Chart3DScatter, labels, series...))
}

// Line3DChart 3D 折线图。
func Line3DChart(key string, labels []string, series ...Series) *Node {
	return Chart3DView(key, NewChart3D(Chart3DLine, labels, series...))
}

// SetView 设置视角（度）与缩放：拖动交互后想复位就调它。
func (c *Chart3D) SetView(yaw, pitch, zoom float32) {
	if zoom <= 0 {
		zoom = 1
	}
	c.yaw, c.pitch, c.zoom = c3wrapAngle(yaw), clampPitch(pitch), zoom
	c.cache.viewInit = true
}

// View 当前视角（度）与缩放。
func (c *Chart3D) View() (yaw, pitch, zoom float32) { return c.yaw, c.pitch, c.zoom }

// Rows 解析后的行数。
func (c *Chart3D) RowsN() int { r, _ := c.dims(); return r }

// ColsN 解析后的列数。
func (c *Chart3D) ColsN() int { r, _ := c.dims(); return r }

// applyDefaults 初始化运行态视角（只在首次绘制时执行一次，之后留给交互改）。
func (c *Chart3D) applyDefaults() {
	if c.cache.viewInit {
		return
	}
	c.yaw, c.pitch, c.zoom = c.Yaw, c.Pitch, c.Zoom
	if c.yaw == 0 {
		c.yaw = -38
	}
	if c.pitch == 0 {
		c.pitch = 26
	}
	if c.zoom <= 0 {
		c.zoom = 1
	}
	c.pitch = clampPitch(c.pitch)
	if c.BarGap <= 0 {
		c.BarGap = 0.18
	}
	if c.BarGap > 0.6 {
		c.BarGap = 0.6
	}
	c.cache.viewInit = true
}

// dims 解析矩阵维度（行 = 系列数，列 = 最长 Values / Labels）。
func (c *Chart3D) dims() (rows, cols int) {
	if c.Rows > 0 && c.Cols > 0 {
		return c.Rows, c.Cols
	}
	rows = len(c.Series)
	if rows == 0 {
		return 0, 0
	}
	cols = len(c.Labels)
	for _, s := range c.Series {
		if len(s.Values) > cols {
			cols = len(s.Values)
		}
	}
	return rows, cols
}

// value 取第 row 行第 col 列的值（越界返回 0）。
func (c *Chart3D) value(row, col int) float64 {
	if c.Rows > 0 && c.Cols > 0 {
		if len(c.Series) == 0 || col < 0 || col >= c.Cols {
			return 0
		}
		i := row*c.Cols + col
		v := c.Series[0].Values
		if i < 0 || i >= len(v) {
			return 0
		}
		return v[i]
	}
	if row < 0 || row >= len(c.Series) {
		return 0
	}
	v := c.Series[row].Values
	if col < 0 || col >= len(v) {
		return 0
	}
	return v[col]
}

// extent 值域（柱 / 曲面 / 散点都从 0 起算，负数向下延伸）。
func (c *Chart3D) extent() (lo, hi float64) {
	rows, cols := c.dims()
	lo, hi = 0, 0
	first := true
	for r := 0; r < rows; r++ {
		for col := 0; col < cols; col++ {
			v := c.value(r, col)
			if first {
				lo, hi, first = v, v, false
				continue
			}
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	if lo > 0 {
		lo = 0
	}
	if hi < 0 {
		hi = 0
	}
	if hi-lo < 1e-9 {
		hi = lo + 1
	}
	return lo, hi
}

// seriesColor 第 row 行的基色：Series.Color → Palette → 内置调色板。
func (c *Chart3D) seriesColor(row int) gpu.Paint {
	if row >= 0 && row < len(c.Series) {
		if p := parseColor(c.Series[row].Color); p.A > 0 {
			return p
		}
	}
	if len(c.Palette) > 0 {
		if p := parseColor(c.Palette[row%len(c.Palette)]); p.A > 0 {
			return p
		}
	}
	return parseColor(chart3DPalette[row%len(chart3DPalette)])
}

// rowName 第 row 行名称（图例用）。
func (c *Chart3D) rowName(row int) string {
	if row >= 0 && row < len(c.Series) && c.Series[row].Name != "" {
		return c.Series[row].Name
	}
	if c.Rows > 0 && c.Cols > 0 {
		return "row " + strconv.Itoa(row+1)
	}
	return "系列 " + strconv.Itoa(row+1)
}

// colName 第 col 列名称（X 轴标签用）。
func (c *Chart3D) colName(col int) string {
	if col >= 0 && col < len(c.Labels) && c.Labels[col] != "" {
		return c.Labels[col]
	}
	return strconv.Itoa(col + 1)
}

// chartInteractive3DNode 命中路径上最近的、开启交互的 3D 图表节点（滚轮缩放用）。
//
// 与 2D 图表一致：交互中的 3D 图表优先吃掉滚轮做缩放，外层滚动容器不再滚。
func chartInteractive3DNode(a *App, x, y float32) *Node {
	if a == nil || a.root == nil {
		return nil
	}
	n := hitTest(a.root, x, y, 0, a)
	for c := n; c != nil; c = c.Parent {
		if c.Kind == KChart3D && c.Chart3D != nil && c.Chart3D.Interactive && c.OnScroll != nil {
			return c
		}
	}
	return nil
}

// pickAt 在节点坐标 (x,y) 上找最近的数据锚点（阈值 26 逻辑像素）。
func (c *Chart3D) pickAt(x, y float32) (row, col int, ok bool) {
	best := float32(26 * 26)
	for _, a := range c.cache.anchors {
		dx, dy := a.x-x, a.y-y
		d := dx*dx + dy*dy
		if d <= best {
			best = d
			row, col, ok = a.row, a.col, true
		}
	}
	return row, col, ok
}

// c3wrapAngle 角度归一到 (-180, 180]。
func c3wrapAngle(a float32) float32 {
	for a > 180 {
		a -= 360
	}
	for a <= -180 {
		a += 360
	}
	return a
}

// clampPitch 俯仰角限制在 ±85°（避免万向节附近的翻转）。
func clampPitch(p float32) float32 {
	if p > 85 {
		return 85
	}
	if p < -85 {
		return -85
	}
	return p
}

// geomRect 便捷构造矩形。
func geomRect(x, y, w, h float32) geom.Rect {
	return geom.Rect{X: x, Y: y, W: w, H: h}
}
