// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"math"
	"strconv"

	"github.com/2252688138/Guis/internal/geom"
	"github.com/2252688138/Guis/internal/gpu"
)

// chart3dLayout 一次绘制的几何：标题 / 图例 / 3D 绘图区 + 投影参数。
type chart3dLayout struct {
	r      geom.Rect
	plot   geom.Rect
	legend geom.Rect
	title  geom.Rect
	scale  float32 // 逻辑像素 → 纹理像素
	view   c3view
	rows   int
	cols   int
}

// chart3dTitleH 标题行高；chart3dAxisW 值轴标签宽度；chart3dLabelH 列标签行高。
const (
	chart3dTitleH float32 = 20
	chart3dAxisW  float32 = 34
	chart3dLabelH float32 = 16
)

// layout3D 计算 3D 图表几何。scale 为纹理设备像素比。
func (c *Chart3D) layout3D(r geom.Rect, scale float32) chart3dLayout {
	lg := chart3dLayout{r: r, scale: scale}
	lg.rows, lg.cols = c.dims()
	pad := float32(10)
	inner := geom.Rect{X: r.X + pad, Y: r.Y + pad, W: r.W - pad*2, H: r.H - pad*2}
	if inner.W < 16 || inner.H < 16 {
		lg.plot = geom.Rect{X: r.X, Y: r.Y, W: maxf(r.W, 1), H: maxf(r.H, 1)}
		lg.view = c.view3D(lg)
		return lg
	}
	if c.Title != "" {
		lg.title = geom.Rect{X: inner.X, Y: inner.Y, W: inner.W, H: chart3dTitleH}
		inner.Y += chart3dTitleH
		inner.H -= chart3dTitleH
	}
	if c.ShowLegend && len(c.Series) > 0 {
		lg.legend = geom.Rect{X: inner.X, Y: inner.Y, W: inner.W, H: chartLegendH}
		inner.Y += chartLegendH + 2
		inner.H -= chartLegendH + 2
	}
	lg.plot = geom.Rect{
		X: inner.X + chart3dAxisW,
		Y: inner.Y + 2,
		W: inner.W - chart3dAxisW - 4,
		H: inner.H - 2 - chart3dLabelH,
	}
	if lg.plot.W < 16 || lg.plot.H < 16 {
		lg.plot = inner
	}
	lg.view = c.view3D(lg)
	return lg
}

// view3D 由运行态视角构造投影参数（模型中心、焦距、屏幕中心）。
func (c *Chart3D) view3D(lg chart3dLayout) c3view {
	yaw := float64(c.yaw) * math.Pi / 180
	pitch := float64(c.pitch) * math.Pi / 180
	side := minf(lg.plot.W, lg.plot.H*1.15)
	if side < 8 {
		side = 8
	}
	zoom := c.zoom
	if zoom <= 0.05 {
		zoom = 0.05
	}
	return c3view{
		sinY: float32(math.Sin(yaw)), cosY: float32(math.Cos(yaw)),
		sinP: float32(math.Sin(pitch)), cosP: float32(math.Cos(pitch)),
		dist: 3.6 / zoom,
		oy:   0.42,
		f:    2.15 * side,
		cx:   lg.plot.W * 0.5,
		cy:   lg.plot.H * 0.56,
	}
}

// paintChart3D 绘制 3D 图表节点。
func (a *App) paintChart3D(n *Node, r geom.Rect) {
	c := n.Chart3D
	if c == nil || r.W <= 1 || r.H <= 1 {
		return
	}
	c.applyDefaults()
	lg := c.layout3D(r, a.effScale()*a.textureSS())
	if tex := a.chart3DTexture(c, lg); tex != nil {
		a.r.DrawImage(gpu.Image{
			Rect: lg.plot, Tex: tex,
			Tint: gpu.Paint{R: 1, G: 1, B: 1, A: 1},
		})
	}
	a.paintChart3DText(c, lg)
}

// chart3DTexture 取（必要时重建）3D 场景纹理：数据 / 视角 / 尺寸任一变化才重新光栅。
func (a *App) chart3DTexture(c *Chart3D, lg chart3dLayout) *gpu.Texture {
	w := int(math.Round(float64(lg.plot.W * lg.scale)))
	h := int(math.Round(float64(lg.plot.H * lg.scale)))
	if w <= 0 || h <= 0 {
		return nil
	}
	// 3D 每格要画多个面，像素上限压得比 2D 图表低一些，避免一次性几十 MB。
	const maxSide = 1600
	if w > maxSide {
		w = maxSide
	}
	if h > maxSide {
		h = maxSide
	}
	key := c.fingerprint3D(w, h)
	if c.cache.tex != nil && c.cache.key == key && c.cache.w == w && c.cache.h == h {
		return c.cache.tex
	}
	pix := c.raster3D(w, h, lg)
	if pix == nil {
		return nil
	}
	if c.cache.tex != nil {
		a.r.DeleteTexture(c.cache.tex)
		c.cache.tex = nil
	}
	t := a.r.NewTextureRGBA(w, h, pix)
	if t == nil {
		return nil
	}
	c.cache.tex, c.cache.key, c.cache.w, c.cache.h = t, key, w, h
	return t
}

// fingerprint3D 场景指纹：尺寸 + 类型 + 视角 + 开关 + 全部数据 / 标签 / 颜色。
func (c *Chart3D) fingerprint3D(w, h int) uint64 {
	const prime = 1099511628211
	h64 := uint64(1469598103934665603)
	mixU := func(v uint64) { h64 = (h64 ^ v) * prime }
	mixF := func(v float64) { h64 = (h64 ^ math.Float64bits(v)) * prime }
	mixU(uint64(w))
	mixU(uint64(h))
	mixU(uint64(c.Kind))
	mixF(float64(c.yaw))
	mixF(float64(c.pitch))
	mixF(float64(c.zoom))
	mixF(float64(c.BarGap))
	var flags uint64
	if c.ShowGrid {
		flags |= 1
	}
	if c.ShowAxis {
		flags |= 2
	}
	if c.ShowLegend {
		flags |= 4
	}
	mixU(flags)
	rows, cols := c.dims()
	mixU(uint64(rows)*10007 + uint64(cols))
	for r := 0; r < rows; r++ {
		for col := 0; col < cols; col++ {
			mixF(c.value(r, col))
		}
	}
	mixU(c3hashStr(c.BG))
	for _, s := range c.Series {
		mixU(c3hashStr(s.Color))
		mixU(c3hashStr(s.Name))
	}
	for _, l := range c.Labels {
		mixU(c3hashStr(l))
	}
	for _, p := range c.Palette {
		mixU(c3hashStr(p))
	}
	return h64
}

// c3hashStr 字符串 FNV-1a（指纹混入用）。
func c3hashStr(s string) uint64 {
	const prime = 1099511628211
	h := uint64(1469598103934665603)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * prime
	}
	return h
}

// paintChart3DText 轴标签 / 值刻度 / 图例 / 标题（原生文本，不进纹理）。
func (a *App) paintChart3DText(c *Chart3D, lg chart3dLayout) {
	label := a.fonts.get(chartLabelSize, 500)
	if label == nil || lg.plot.W <= 0 {
		return
	}
	dim := C(ColTextMuted)
	if c.Title != "" && lg.title.H > 0 {
		w := label.Measure(c.Title)
		a.r.TextRun(gpu.TextRun{
			X:     lg.title.X + (lg.title.W-w)/2,
			Y:     lg.title.Y + (lg.title.H-label.LineHeight)/2,
			Text:  c.Title,
			Font:  label,
			Color: C(ColText),
		})
	}
	m := c.model()
	if m.rows <= 0 || m.cols <= 0 {
		return
	}
	// 列标签：按列中心投影到屏幕 X，统一落在绘图区底部一行。
	step := 1
	if m.cols > 10 {
		step = (m.cols + 9) / 10
	}
	zMid := m.z0 + m.cellD*float32(m.rows)*0.5
	baseY := lg.plot.Y + lg.plot.H + 1
	for col := 0; col < m.cols; col += step {
		name := c.colName(col)
		cx := m.x0 + (float32(col)+0.5)*m.cellW
		sp, _ := lg.view.project(cx, 0, zMid)
		w := label.Measure(name)
		a.r.TextRun(gpu.TextRun{
			X:     lg.plot.X + sp.X - w/2,
			Y:     baseY,
			Text:  name,
			Font:  label,
			Color: dim,
		})
	}
	// 值轴刻度：把零轴后侧的竖直轴投影出来，文字右对齐贴左侧。
	if c.ShowAxis {
		zBack := m.z0
		if spA, _ := lg.view.project(m.x0, 0, m.z0); true {
			spB, _ := lg.view.project(m.x0, 0, m.z0+m.cellD*float32(m.rows))
			if spB.Y > spA.Y {
				zBack = m.z0 + m.cellD*float32(m.rows)
			}
		}
		for _, v := range c.tickValues(3) {
			ty := m.norm(v) * m.height
			sp, _ := lg.view.project(m.x0, ty, zBack)
			text := formatChart3DValue(v, c.Unit)
			w := label.Measure(text)
			a.r.TextRun(gpu.TextRun{
				X:     lg.plot.X + sp.X - w - 3,
				Y:     lg.plot.Y + sp.Y - label.LineHeight/2,
				Text:  text,
				Font:  label,
				Color: dim,
			})
		}
	}
	// 图例：右上角一行，放不下就截断（3D 图表的图例只是配色索引）。
	if c.ShowLegend && lg.legend.H > 0 && len(c.Series) > 0 {
		x := lg.legend.X
		lim := lg.legend.X + lg.legend.W
		for r := range c.Series {
			name := c.rowName(r)
			w := label.Measure(name)
			if x+w+14 > lim {
				break
			}
			sw := float32(8)
			cy := lg.legend.Y + (lg.legend.H-sw)/2
			a.r.Rect(gpu.Shape{
				Rect: geom.Rect{X: x, Y: cy, W: sw, H: sw},
				Fill: c.seriesColor(r),
			})
			a.r.TextRun(gpu.TextRun{
				X:     x + sw + 4,
				Y:     lg.legend.Y + (lg.legend.H-label.LineHeight)/2,
				Text:  name,
				Font:  label,
				Color: C(ColTextDim),
			})
			x += sw + 4 + w + 12
		}
	}
}

// tickValues 值轴刻度（均匀 3 档，含最小 / 最大）。
func (c *Chart3D) tickValues(n int) []float64 {
	lo, hi := c.extent()
	if n < 2 {
		n = 2
	}
	out := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, lo+(hi-lo)*float64(i)/float64(n-1))
	}
	return out
}

// formatChart3DValue 刻度文字（带单位）。
func formatChart3DValue(v float64, unit string) string {
	s := strconv.FormatFloat(v, 'g', 3, 64)
	if unit != "" {
		s += unit
	}
	return s
}
