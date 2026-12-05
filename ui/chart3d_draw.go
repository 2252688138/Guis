// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"math"
	"sort"

	"github.com/2252688138/Guis/internal/gpu"
)

// 3D 矢量层光栅：模型空间右手系（x 向右、y 向上、z 向观察者），
// 经 yaw/pitch 旋转后做透视投影，按「画家算法」远→近填充多边形。
// 坐标单位是逻辑像素，相对绘图区左上角；贴纹理时再乘设备像素比。

// fpt3 模型空间顶点。
type fpt3 [3]float32

// c3view 一次绘制的投影参数。
type c3view struct {
	sinY, cosY, sinP, cosP float32
	dist                   float32 // 相机到模型中心的距离
	ox, oy, oz             float32 // 模型中心
	f                      float32 // 焦距（逻辑像素）
	cx, cy                 float32 // 屏幕中心（相对绘图区）
}

// toCam 模型坐标 → 相机空间（相机在原点、看向 +z）。
func (v *c3view) toCam(x, y, z float32) (float32, float32, float32) {
	x -= v.ox
	y -= v.oy
	z -= v.oz
	x1 := x*v.cosY + z*v.sinY
	z1 := -x*v.sinY + z*v.cosY
	y2 := y*v.cosP - z1*v.sinP
	z2 := y*v.sinP + z1*v.cosP
	return x1, y2, v.dist + z2
}

// rot 只做旋转（法线用）。
func (v *c3view) rot(x, y, z float32) (float32, float32, float32) {
	x1 := x*v.cosY + z*v.sinY
	z1 := -x*v.sinY + z*v.cosY
	y2 := y*v.cosP - z1*v.sinP
	z2 := y*v.sinP + z1*v.cosP
	return x1, y2, z2
}

// project 模型坐标 → 屏幕（逻辑像素，相对绘图区）+ 相机深度（越大越远）。
func (v *c3view) project(x, y, z float32) (fpt, float32) {
	cx, cy, cz := v.toCam(x, y, z)
	if cz < 0.05 {
		cz = 0.05
	}
	s := v.f / cz
	return fpt{X: v.cx + cx*s, Y: v.cy - cy*s}, cz
}

// c3face 一个待填充的多边形面（3 或 4 个顶点）。
type c3face struct {
	pts [4]fpt
	n   int
	z   float32
	p   gpu.Paint
}

// c3dot 一个待填充的圆点（散点）。
type c3dot struct {
	x, y, r float32
	z       float32
	p       gpu.Paint
}

// c3poly 一条待描边的折线。
type c3poly struct {
	pts []fpt
	z   float32
	p   gpu.Paint
	w   float32
}

// c3builder 收集一帧的绘制图元。
type c3builder struct {
	view    c3view
	scale   float32 // 逻辑像素 → 纹理像素
	ox, oy  float32 // 绘图区在节点内的偏移（拾取锚点用）
	faces   []c3face
	dots    []c3dot
	polys   []c3poly
	anchors []c3anchor
}

// pt 逻辑坐标 → 纹理像素坐标。
func (b *c3builder) pt(p fpt) fpt { return fpt{X: p.X * b.scale, Y: p.Y * b.scale} }

// quad 投影并收集一个四边形面。hint 为朝外法线（模型空间），cull 为真时背面剔除。
func (b *c3builder) quad(base gpu.Paint, gain, nx, ny, nz float32, cull bool, p0, p1, p2, p3 fpt3) {
	cxm := (p0[0] + p1[0] + p2[0] + p3[0]) * 0.25
	cym := (p0[1] + p1[1] + p2[1] + p3[1]) * 0.25
	czm := (p0[2] + p1[2] + p2[2] + p3[2]) * 0.25
	rnx, rny, rnz := b.view.rot(nx, ny, nz)
	if cull {
		ccx, ccy, ccz := b.view.toCam(cxm, cym, czm)
		if rnx*ccx+rny*ccy+rnz*ccz >= 0 {
			return
		}
	}
	d := rnx*0.42 + rny*0.78 + rnz*0.46
	if d < 0 {
		d = 0
	}
	lit := (0.48 + 0.62*d) * gain
	var f c3face
	f.n = 4
	f.p = c3shade(base, lit)
	s0, z0 := b.view.project(p0[0], p0[1], p0[2])
	s1, z1 := b.view.project(p1[0], p1[1], p1[2])
	s2, z2 := b.view.project(p2[0], p2[1], p2[2])
	s3, z3 := b.view.project(p3[0], p3[1], p3[2])
	f.pts[0], f.pts[1], f.pts[2], f.pts[3] = b.pt(s0), b.pt(s1), b.pt(s2), b.pt(s3)
	f.z = (z0 + z1 + z2 + z3) * 0.25
	b.faces = append(b.faces, f)
}

// tri 投影并收集一个三角形面。
func (b *c3builder) tri(base gpu.Paint, gain, nx, ny, nz float32, cull bool, p0, p1, p2 fpt3) {
	cxm := (p0[0] + p1[0] + p2[0]) / 3
	cym := (p0[1] + p1[1] + p2[1]) / 3
	czm := (p0[2] + p1[2] + p2[2]) / 3
	rnx, rny, rnz := b.view.rot(nx, ny, nz)
	if cull {
		ccx, ccy, ccz := b.view.toCam(cxm, cym, czm)
		if rnx*ccx+rny*ccy+rnz*ccz >= 0 {
			return
		}
	}
	d := rnx*0.42 + rny*0.78 + rnz*0.46
	if d < 0 {
		d = 0
	}
	lit := (0.48 + 0.62*d) * gain
	var f c3face
	f.n = 3
	f.p = c3shade(base, lit)
	s0, z0 := b.view.project(p0[0], p0[1], p0[2])
	s1, z1 := b.view.project(p1[0], p1[1], p1[2])
	s2, z2 := b.view.project(p2[0], p2[1], p2[2])
	f.pts[0], f.pts[1], f.pts[2] = b.pt(s0), b.pt(s1), b.pt(s2)
	f.z = (z0 + z1 + z2) / 3
	b.faces = append(b.faces, f)
}

// anchor 记录一个数据元素的屏幕锚点（相对节点左上角）。
func (b *c3builder) anchor(x, y, z float32, row, col int) {
	s, _ := b.view.project(x, y, z)
	b.anchors = append(b.anchors, c3anchor{x: b.ox + s.X, y: b.oy + s.Y, row: row, col: col})
}

// c3shade 按亮度系数着色（保留原 alpha）。
func c3shade(p gpu.Paint, k float32) gpu.Paint {
	r := p.R * k
	g := p.G * k
	bl := p.B * k
	if r > 1 {
		r = 1
	}
	if g > 1 {
		g = 1
	}
	if bl > 1 {
		bl = 1
	}
	return gpu.Paint{R: r, G: g, B: bl, A: p.A}
}

// c3mix 两个颜色按 t（0~1）线性插值。
func c3mix(a, b gpu.Paint, t float32) gpu.Paint {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return gpu.Paint{
		R: a.R + (b.R-a.R)*t,
		G: a.G + (b.G-a.G)*t,
		B: a.B + (b.B-a.B)*t,
		A: a.A + (b.A-a.A)*t,
	}
}

// chart3dModel 归一化模型尺寸：列方向占 x∈[-0.5,0.5]，行方向占 z，值方向占 y。
type chart3dModel struct {
	rows, cols int
	lo, hi     float64
	cellW      float32
	cellD      float32
	x0, z0     float32 // 场左下角
	height     float32 // 值方向总高度
}

// model 由数据推出归一化尺寸。
func (c *Chart3D) model() chart3dModel {
	rows, cols := c.dims()
	m := chart3dModel{rows: rows, cols: cols, height: 0.95}
	if rows <= 0 || cols <= 0 {
		return m
	}
	m.lo, m.hi = c.extent()
	m.cellW = 1 / float32(cols)
	d := float32(rows) / float32(cols)
	if d < 0.45 {
		d = 0.45
	}
	if d > 1.6 {
		d = 1.6
	}
	m.cellD = 0.9 * d / float32(rows)
	m.x0 = -0.5
	m.z0 = -0.45 * d
	return m
}

// norm 值 → [0,1]（相对值域）。
func (m chart3dModel) norm(v float64) float32 {
	if m.hi-m.lo < 1e-12 {
		return 0
	}
	f := float32((v - m.lo) / (m.hi - m.lo))
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return f
}

// zeroY 零值所在的模型高度（有负数时零平面抬高）。
func (m chart3dModel) zeroY() float32 {
	if m.hi-m.lo < 1e-12 {
		return 0
	}
	f := float32((0 - m.lo) / (m.hi - m.lo))
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return f * m.height
}

// buildBars 3D 柱状：每格一根长方体（顶面 + 4 个可见侧面）。
func (c *Chart3D) buildBars(b *c3builder, m chart3dModel) {
	if m.rows <= 0 || m.cols <= 0 {
		return
	}
	gap := c.BarGap
	if gap <= 0 {
		gap = 0.18
	}
	keep := 1 - gap
	zero := m.zeroY()
	for r := 0; r < m.rows; r++ {
		base := c.seriesColor(r)
		for col := 0; col < m.cols; col++ {
			yt := m.norm(c.value(r, col)) * m.height
			if math.Abs(float64(yt-zero)) < 1e-4 {
				continue
			}
			hx := m.cellW * keep * 0.5
			hz := m.cellD * keep * 0.5
			cx := m.x0 + (float32(col)+0.5)*m.cellW
			cz := m.z0 + (float32(r)+0.5)*m.cellD
			x0, x1 := cx-hx, cx+hx
			z0, z1 := cz-hz, cz+hz
			lo, hi := yt, zero
			if lo > hi {
				lo, hi = hi, lo
			}
			// 顶面（法线朝上，提亮一点让层次更清楚）
			b.quad(base, 1.16, 0, 1, 0, true,
				fpt3{x0, hi, z0}, fpt3{x0, hi, z1}, fpt3{x1, hi, z1}, fpt3{x1, hi, z0})
			// 四个侧面
			b.quad(base, 1, 0, 0, -1, true,
				fpt3{x0, lo, z0}, fpt3{x1, lo, z0}, fpt3{x1, hi, z0}, fpt3{x0, hi, z0})
			b.quad(base, 1, 0, 0, 1, true,
				fpt3{x1, lo, z1}, fpt3{x0, lo, z1}, fpt3{x0, hi, z1}, fpt3{x1, hi, z1})
			b.quad(base, 1, -1, 0, 0, true,
				fpt3{x0, lo, z1}, fpt3{x0, lo, z0}, fpt3{x0, hi, z0}, fpt3{x0, hi, z1})
			b.quad(base, 1, 1, 0, 0, true,
				fpt3{x1, lo, z0}, fpt3{x1, lo, z1}, fpt3{x1, hi, z1}, fpt3{x1, hi, z0})
			b.anchor(cx, hi, cz, r, col)
		}
	}
}

// buildSurface 3D 曲面：矩阵单元抬升成两个三角形，按高度在基色与高亮色间插值。
func (c *Chart3D) buildSurface(b *c3builder, m chart3dModel) {
	if m.rows < 2 || m.cols < 2 {
		// 退化成散点，至少能看
		c.buildScatter(b, m)
		return
	}
	low := c3shade(c.seriesColor(0), 0.72)
	high := c3shade(c.seriesColor(0), 1.35)
	hgt := func(r, col int) float32 {
		return m.norm(c.value(r, col)) * m.height
	}
	px := func(col int) float32 { return m.x0 + (float32(col)+0.5)*m.cellW }
	pz := func(r int) float32 { return m.z0 + (float32(r)+0.5)*m.cellD }
	for r := 0; r < m.rows-1; r++ {
		for col := 0; col < m.cols-1; col++ {
			h00, h10 := hgt(r, col), hgt(r, col+1)
			h01, h11 := hgt(r+1, col), hgt(r+1, col+1)
			x0, x1 := px(col), px(col+1)
			z0, z1 := pz(r), pz(r+1)
			avg := (h00 + h10 + h01 + h11) * 0.25
			paint := c3mix(low, high, avg/m.height)
			b.tri(paint, 1, 0, 1, 0, false,
				fpt3{x0, h00, z0}, fpt3{x1, h10, z0}, fpt3{x1, h11, z1})
			b.tri(paint, 1, 0, 1, 0, false,
				fpt3{x0, h00, z0}, fpt3{x1, h11, z1}, fpt3{x0, h01, z1})
			b.anchor((x0+x1)*0.5, avg, (z0+z1)*0.5, r, col)
		}
	}
}

// buildScatter 3D 散点：每个值一个空间点，半径随深度缩放。
func (c *Chart3D) buildScatter(b *c3builder, m chart3dModel) {
	if m.rows <= 0 || m.cols <= 0 {
		return
	}
	for r := 0; r < m.rows; r++ {
		base := c.seriesColor(r)
		for col := 0; col < m.cols; col++ {
			n := m.norm(c.value(r, col))
			cx := m.x0 + (float32(col)+0.5)*m.cellW
			cz := m.z0 + (float32(r)+0.5)*m.cellD
			cy := n * m.height
			sp, z := b.view.project(cx, cy, cz)
			if z < 0.05 {
				continue
			}
			rad := b.view.f / z * 0.016
			if rad < 1.2 {
				rad = 1.2
			}
			if rad > 26 {
				rad = 26
			}
			b.dots = append(b.dots, c3dot{
				x: sp.X * b.scale, y: sp.Y * b.scale, r: rad * b.scale,
				z: z, p: c3shade(base, 0.65+0.55*n),
			})
			b.anchor(cx, cy, cz, r, col)
		}
	}
}

// buildLines 3D 折线：每行在各自的行平面上连成一条空间折线。
func (c *Chart3D) buildLines(b *c3builder, m chart3dModel) {
	if m.rows <= 0 || m.cols <= 0 {
		return
	}
	for r := 0; r < m.rows; r++ {
		base := c.seriesColor(r)
		cz := m.z0 + (float32(r)+0.5)*m.cellD
		pts := make([]fpt, 0, m.cols)
		var zsum float32
		for col := 0; col < m.cols; col++ {
			cx := m.x0 + (float32(col)+0.5)*m.cellW
			cy := m.norm(c.value(r, col)) * m.height
			sp, z := b.view.project(cx, cy, cz)
			pts = append(pts, fpt{X: sp.X * b.scale, Y: sp.Y * b.scale})
			zsum += z
			b.anchor(cx, cy, cz, r, col)
		}
		if len(pts) < 2 {
			continue
		}
		b.polys = append(b.polys, c3poly{pts: pts, z: zsum / float32(len(pts)), p: base, w: 2})
	}
}

// buildGrid 底面网格 + 坐标轴箱线（作为细折线，先于柱面绘制）。
func (c *Chart3D) buildGrid(b *c3builder, m chart3dModel) {
	if m.rows <= 0 || m.cols <= 0 {
		return
	}
	grid := C(ColLine).WithAlpha(0.5)
	axis := C(ColTextMuted).WithAlpha(0.85)
	const yy float32 = 0
	span := m.z0*2 + m.cellD*float32(m.rows)
	x0, x1 := m.x0, m.x0+1
	z0, z1 := m.z0, m.z0+span
	add := func(xa, za, xb, zb float32, p gpu.Paint) {
		a, _ := b.view.project(xa, yy, za)
		bb, _ := b.view.project(xb, yy, zb)
		b.polys = append(b.polys, c3poly{pts: []fpt{b.pt(a), b.pt(bb)}, p: p, w: 1})
	}
	for col := 0; col <= m.cols; col++ {
		x := x0 + float32(col)*m.cellW
		add(x, z0, x, z1, grid)
	}
	for r := 0; r <= m.rows; r++ {
		z := z0 + float32(r)*m.cellD
		add(x0, z, x1, z, grid)
	}
	// 三条轴：x（列方向）、z（行方向）、y（值方向）用主题色描一遍
	add(x0, z0, x1, z0, axis)
	add(x0, z0, x0, z1, axis)
	ya, _ := b.view.project(x0, 0, z0)
	yb, _ := b.view.project(x0, m.height, z0)
	b.polys = append(b.polys, c3poly{pts: []fpt{b.pt(ya), b.pt(yb)}, p: axis, w: 1.2})
}

// raster3D 把 3D 场景光栅成 w×h 的 RGBA（直通道 alpha），供纹理上传。
func (c *Chart3D) raster3D(w, h int, lg chart3dLayout) []byte {
	cv := newCanvas(w, h)
	if cv == nil {
		return nil
	}
	if bg := parseColor(c.BG); bg.A > 0 {
		cv.fillPoly([]fpt{
			{0, 0}, {float32(w), 0}, {float32(w), float32(h)}, {0, float32(h)},
		}, bg)
	}
	m := c.model()
	b := &c3builder{
		view: lg.view, scale: lg.scale, ox: lg.plot.X, oy: lg.plot.Y,
	}
	// 底面网格 / 轴先画：柱面后画自然覆盖它
	if c.ShowGrid || c.ShowAxis {
		c.buildGrid(b, m)
	}
	switch c.Kind {
	case Chart3DBars:
		c.buildBars(b, m)
	case Chart3DSurface:
		c.buildSurface(b, m)
	case Chart3DScatter:
		c.buildScatter(b, m)
	case Chart3DLine:
		c.buildLines(b, m)
	}
	// 画家算法：远 → 近
	sort.SliceStable(b.faces, func(i, j int) bool { return b.faces[i].z > b.faces[j].z })
	for _, f := range b.faces {
		cv.fillPoly(f.pts[:f.n], f.p)
	}
	if len(b.polys) > 0 {
		sort.SliceStable(b.polys, func(i, j int) bool { return b.polys[i].z > b.polys[j].z })
		for _, p := range b.polys {
			cv.strokePoly(p.pts, maxf(1, p.w*lg.scale), p.p, false)
		}
	}
	if len(b.dots) > 0 {
		sort.SliceStable(b.dots, func(i, j int) bool { return b.dots[i].z > b.dots[j].z })
		for _, d := range b.dots {
			cv.disc(d.x, d.y, d.r, d.p)
		}
	}
	c.cache.anchors = append(c.cache.anchors[:0], b.anchors...)
	c.cache.anchorsOK = true
	return cv.result()
}
