// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 的 CPU 光栅内核：直通道 alpha 的 RGBA 缓冲 + 覆盖率抗锯齿图元。
//
// 与 chart_raster.go 的 canvas 不同：这里 **不做** 全局超采样（chartSS=2 会让
// 1080p 缓冲涨到 4 倍内存、每帧多 4 倍填充），抗锯齿靠逐像素覆盖率（SDF /
// 子样本扫描线）实现，坐标一律是设备像素。裁剪栈与脏矩形也维护在这层。

import (
	"bytes"
	"image"
	"math"
	"runtime"
	"sync"

	"github.com/2252688138/Guis/internal/gpu"
	"github.com/2252688138/Guis/internal/text"
)

// surfaceClip 轴对齐裁剪矩形（设备像素，右 / 下开区间）。
type surfaceClip struct{ x0, y0, x1, y1 float32 }

// surfaceBuf 直通道 alpha 的像素缓冲（1 像素 = 1 设备像素）。
type surfaceBuf struct {
	w, h int
	pix  []byte // 直通道 RGBA，长度 w*h*4

	clip  surfaceClip
	stack []surfaceClip

	// clipRad 当前裁剪的圆角半径（0 = 纯矩形裁剪），与 stack 同步压栈。
	clipRad  float32
	radStack []float32

	// shade 当前画笔（非空时图元按像素位置取渐变颜色，传入的 p 只作透明度基线）。
	shade *surfaceShade

	// dirty 脏矩形（设备像素，右 / 下开区间）；x1 <= x0 表示无脏区。
	dirty [4]int

	// par 大图块按行并行光栅（Surface.SetParallelRaster 打开）。
	// 只作用在「像素行互不重叠」的图像采样循环上，不改变绘制顺序与结果。
	par bool

	// polyCov / polyXs 多边形填充的临时缓冲（波形 / 面积图每帧都调，避免每帧分配）。
	polyCov []float32
	polyXs  []float32

	// 纯色画笔的预解析结果：像素循环内不再重复 clamp8（每像素省 3 次浮点乘法 + 边界）。
	pa, prf, pgf, pbf float32
	pr8, pg8, pb8     byte
	// 上次解析的画笔原值（4 个 float 直接比较，比哈希安全：不会碰撞成错色）。
	pR, pG, pB, pA float32
	pValid         bool
}

// newSurfaceBuf 创建缓冲（脏区初始为空）。
func newSurfaceBuf(w, h int) *surfaceBuf {
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	b := &surfaceBuf{w: w, h: h, pix: make([]byte, w*h*4)}
	b.clip = surfaceClip{0, 0, float32(w), float32(h)}
	b.clearDirty()
	return b
}

// clearDirty 清空脏区。
func (b *surfaceBuf) clearDirty() {
	b.dirty[0], b.dirty[1] = b.w, b.h
	b.dirty[2], b.dirty[3] = 0, 0
}

// dirtyArea 返回脏区（右 / 下开区间），无脏区时返回 ok=false。
func (b *surfaceBuf) dirtyArea() (x0, y0, x1, y1 int, ok bool) {
	if b == nil || b.dirty[2] <= b.dirty[0] || b.dirty[3] <= b.dirty[1] {
		return 0, 0, 0, 0, false
	}
	return b.dirty[0], b.dirty[1], b.dirty[2], b.dirty[3], true
}

// subImage 把脏矩形区域拷成连续缓冲（供 UpdateTextureRGBA 局部上传）。
func (b *surfaceBuf) subImage(x0, y0, x1, y1 int) []byte {
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 {
		return nil
	}
	out := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		src := ((y0 + y) * b.w * 4) + x0*4
		copy(out[y*w*4:(y+1)*w*4], b.pix[src:src+w*4])
	}
	return out
}

// pushClip 与当前裁剪求交。
func (b *surfaceBuf) pushClip(c surfaceClip) {
	b.stack = append(b.stack, b.clip)
	b.radStack = append(b.radStack, b.clipRad)
	b.clip = surfaceClip{
		x0: maxf(b.clip.x0, c.x0), y0: maxf(b.clip.y0, c.y0),
		x1: minf(b.clip.x1, c.x1), y1: minf(b.clip.y1, c.y1),
	}
}

// pushClipRound 压入带圆角的裁剪（圆角按 c 的四角计算，裁剪在 blend 层做抗锯齿）。
func (b *surfaceBuf) pushClipRound(c surfaceClip, rad float32) {
	b.pushClip(c)
	if rad > 0 {
		b.clipRad = rad
	}
}

// popClip 恢复上一级裁剪。
func (b *surfaceBuf) popClip() {
	if n := len(b.stack); n > 0 {
		b.clip = b.stack[n-1]
		b.stack = b.stack[:n-1]
	}
	if n := len(b.radStack); n > 0 {
		b.clipRad = b.radStack[n-1]
		b.radStack = b.radStack[:n-1]
	}
}

// clipPix 当前裁剪对应的像素循环范围（像素中心落在裁剪内）。
// 大矩形被局部裁剪后，循环只跑这块：SDF / 覆盖率计算不进裁剪外的像素。
func (b *surfaceBuf) clipPix() (xs, ys, xe, ye int) {
	return int(math.Ceil(float64(b.clip.x0) - 0.5)), int(math.Ceil(float64(b.clip.y0) - 0.5)),
		int(math.Floor(float64(b.clip.x1) - 0.5)), int(math.Floor(float64(b.clip.y1) - 0.5))
}

// markAll 标记整幅脏（外部改写像素 / 尺寸变化时用）。
func (b *surfaceBuf) markAll() {
	if b == nil {
		return
	}
	b.dirty[0], b.dirty[1] = 0, 0
	b.dirty[2], b.dirty[3] = b.w, b.h
}

// clearWhole 整幅（忽略裁剪）覆盖成颜色 p。
func (b *surfaceBuf) clearWhole(p gpu.Paint) {
	if b == nil {
		return
	}
	b.fillRegion([4]int{0, 0, b.w, b.h}, p)
}

// fillRegion 用颜色 p 覆盖矩形（覆盖语义，不混合），并标记脏区。
func (b *surfaceBuf) fillRegion(r [4]int, p gpu.Paint) {
	x0, y0, x1, y1 := r[0], r[1], r[2], r[3]
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > b.w {
		x1 = b.w
	}
	if y1 > b.h {
		y1 = b.h
	}
	if x1 <= x0 || y1 <= y0 {
		return
	}
	a := clamp8(p.A * 255)
	rr, gg, bb := clamp8(p.R*255), clamp8(p.G*255), clamp8(p.B*255)
	for y := y0; y < y1; y++ {
		b.fillSpan(y, x0, x1, rr, gg, bb, a)
	}
}

// eraseRegion 用颜色 p 覆盖矩形，已经等于目标色的行直接跳过：
// 静止画面必须完全不产生脏区，否则每一帧都会白上传一次。
func (b *surfaceBuf) eraseRegion(r [4]int, p gpu.Paint) {
	x0, y0, x1, y1 := r[0], r[1], r[2], r[3]
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > b.w {
		x1 = b.w
	}
	if y1 > b.h {
		y1 = b.h
	}
	if x1 <= x0 || y1 <= y0 {
		return
	}
	a := clamp8(p.A * 255)
	rr, gg, bb := clamp8(p.R*255), clamp8(p.G*255), clamp8(p.B*255)
	pat := make([]byte, (x1-x0)*4)
	for i := 0; i < len(pat); i += 4 {
		pat[i], pat[i+1], pat[i+2], pat[i+3] = rr, gg, bb, a
	}
	for y := y0; y < y1; y++ {
		off := (y*b.w + x0) * 4
		if bytes.Equal(b.pix[off:off+len(pat)], pat) {
			continue
		}
		b.fillSpan(y, x0, x1, rr, gg, bb, a)
	}
}

// blend 在 (x,y) 上以覆盖率 cov 叠加直通道颜色 p。
func (b *surfaceBuf) blend(x, y int, p gpu.Paint, cov float32) {
	if cov <= 0 || x < 0 || y < 0 || x >= b.w || y >= b.h {
		return
	}
	if cx, cy := float32(x)+0.5, float32(y)+0.5; cx < b.clip.x0 || cx > b.clip.x1 || cy < b.clip.y0 || cy > b.clip.y1 {
		return
	}
	if b.clipRad > 0 {
		c := b.clip
		rad := b.clipRad
		hw, hh := (c.x1-c.x0)/2, (c.y1-c.y0)/2
		if rad > minf(hw, hh) {
			rad = minf(hw, hh)
		}
		d := sdRoundRect(float32(x)+0.5, float32(y)+0.5, (c.x0+c.x1)/2, (c.y0+c.y1)/2, hw, hh, rad)
		if d > 0.5 {
			return
		}
		if d > -0.5 {
			cov *= 0.5 - d
		}
	}
	if b.shade != nil {
		p = b.shade.at(x, y)
	}
	sa := p.A * cov
	if sa <= 0 {
		return
	}
	if sa > 1 {
		sa = 1
	}
	i := (y*b.w + x) << 2
	da := float32(b.pix[i+3]) * (1.0 / 255)
	switch {
	case sa >= 0.999:
		// 完全不透明：直接写，省掉一次除法。
		b.pix[i] = clamp8(p.R * 255)
		b.pix[i+1] = clamp8(p.G * 255)
		b.pix[i+2] = clamp8(p.B * 255)
		b.pix[i+3] = 255
	case da <= 0:
		b.pix[i] = clamp8(p.R * 255)
		b.pix[i+1] = clamp8(p.G * 255)
		b.pix[i+2] = clamp8(p.B * 255)
		b.pix[i+3] = clamp8(sa * 255)
	default:
		k := da * (1 - sa)
		inv := 255 / (sa + k)
		b.pix[i] = clamp8((p.R*sa + float32(b.pix[i])*(1.0/255)*k) * inv)
		b.pix[i+1] = clamp8((p.G*sa + float32(b.pix[i+1])*(1.0/255)*k) * inv)
		b.pix[i+2] = clamp8((p.B*sa + float32(b.pix[i+2])*(1.0/255)*k) * inv)
		b.pix[i+3] = clamp8((sa + k) * 255)
	}
	if x < b.dirty[0] {
		b.dirty[0] = x
	}
	if y < b.dirty[1] {
		b.dirty[1] = y
	}
	if x+1 > b.dirty[2] {
		b.dirty[2] = x + 1
	}
	if y+1 > b.dirty[3] {
		b.dirty[3] = y + 1
	}
}

// setPaint 预解析纯色画笔（供 blendFast 用）。
func (b *surfaceBuf) setPaint(p gpu.Paint) {
	b.pa = p.A
	b.pr8, b.pg8, b.pb8 = clamp8(p.R*255), clamp8(p.G*255), clamp8(p.B*255)
	const inv255 = 1.0 / 255
	b.prf = float32(b.pr8) * inv255
	b.pgf = float32(b.pg8) * inv255
	b.pbf = float32(b.pb8) * inv255
}

// blendFast 与 blend 等价，但颜色取 setPaint 的预解析结果，且不做 shade / clipRad 判定
// （调用方保证：无渐变画笔、无圆角裁剪）。用于圆/弧/描边这些逐像素热点，省掉每像素
// 三次 clamp8 与两次判空。
func (b *surfaceBuf) blendFast(x, y int, cov float32, p gpu.Paint) {
	if b.shade != nil || b.clipRad > 0 {
		b.blend(x, y, p, cov) // 渐变 / 圆角裁剪：走完整路径
		return
	}
	if !b.pValid || p.R != b.pR || p.G != b.pG || p.B != b.pB || p.A != b.pA {
		b.pR, b.pG, b.pB, b.pA = p.R, p.G, p.B, p.A
		b.pValid = true
		b.setPaint(p)
	}
	if cov <= 0 || x < 0 || y < 0 || x >= b.w || y >= b.h {
		return
	}
	if cx, cy := float32(x)+0.5, float32(y)+0.5; cx < b.clip.x0 || cx > b.clip.x1 || cy < b.clip.y0 || cy > b.clip.y1 {
		return
	}
	sa := b.pa * cov
	if sa <= 0 {
		return
	}
	if sa > 1 {
		sa = 1
	}
	i := (y*b.w + x) << 2
	da := float32(b.pix[i+3]) * (1.0 / 255)
	switch {
	case sa >= 0.999:
		b.pix[i], b.pix[i+1], b.pix[i+2], b.pix[i+3] = b.pr8, b.pg8, b.pb8, 255
	case da <= 0:
		b.pix[i], b.pix[i+1], b.pix[i+2] = b.pr8, b.pg8, b.pb8
		b.pix[i+3] = clamp8(sa * 255)
	default:
		k := da * (1 - sa)
		inv := 255 / (sa + k)
		b.pix[i] = clamp8((b.prf*sa + float32(b.pix[i])*(1.0/255)*k) * inv)
		b.pix[i+1] = clamp8((b.pgf*sa + float32(b.pix[i+1])*(1.0/255)*k) * inv)
		b.pix[i+2] = clamp8((b.pbf*sa + float32(b.pix[i+2])*(1.0/255)*k) * inv)
		b.pix[i+3] = clamp8((sa + k) * 255)
	}
	if x < b.dirty[0] {
		b.dirty[0] = x
	}
	if y < b.dirty[1] {
		b.dirty[1] = y
	}
	if x+1 > b.dirty[2] {
		b.dirty[2] = x + 1
	}
	if y+1 > b.dirty[3] {
		b.dirty[3] = y + 1
	}
}

// fillSpan 用同一颜色覆盖 [x0,x1) 一行（不透明快路径，按 4 字节模式倍增复制）。
func (b *surfaceBuf) fillSpan(y, x0, x1 int, r, g, bl, a byte) {
	if y < 0 || y >= b.h {
		return
	}
	if x0 < 0 {
		x0 = 0
	}
	if x1 > b.w {
		x1 = b.w
	}
	if x1 <= x0 {
		return
	}
	row := b.pix[y*b.w*4:]
	// 4 字节颜色先铺成 64 字节模式，再按块复制（比逐像素写快，且长度总是 4 的倍数）。
	var pat [64]byte
	for k := 0; k < 64; k += 4 {
		pat[k], pat[k+1], pat[k+2], pat[k+3] = r, g, bl, a
	}
	i := x0 << 2
	end := x1 << 2
	for i < end {
		n := end - i
		if n > 64 {
			n = 64
		}
		copy(row[i:i+n], pat[:n])
		i += n
	}
	if x0 < b.dirty[0] {
		b.dirty[0] = x0
	}
	if y < b.dirty[1] {
		b.dirty[1] = y
	}
	if x1 > b.dirty[2] {
		b.dirty[2] = x1
	}
	if y+1 > b.dirty[3] {
		b.dirty[3] = y + 1
	}
}

// hspan 用颜色 p 覆盖 [xa,xb) 这段，两端按覆盖率抗锯齿（row cov 为纵向覆盖率）。
func (b *surfaceBuf) hspan(y int, xa, xb float32, p gpu.Paint, rowCov float32) {
	if rowCov <= 0 || y < 0 || y >= b.h {
		return
	}
	xa = maxf(xa, b.clip.x0)
	xb = minf(xb, b.clip.x1)
	if xb <= xa {
		return
	}
	ia := int(math.Floor(float64(xa)))
	ib := int(math.Floor(float64(xb)))
	if ia == ib {
		b.blend(ia, y, p, (xb-xa)*rowCov)
		return
	}
	if ia < 0 {
		ia = 0
	}
	if ib >= b.w {
		ib = b.w - 1
	}
	b.blend(ia, y, p, (float32(ia+1)-xa)*rowCov)
	for x := ia + 1; x < ib; x++ {
		b.blend(x, y, p, rowCov)
	}
	b.blend(ib, y, p, (xb-float32(ib))*rowCov)
}

// fillRect 实心矩形（设备像素，边沿按覆盖率抗锯齿）。
func (b *surfaceBuf) fillRect(x0, y0, x1, y1 float32, p gpu.Paint) {
	if p.A <= 0 {
		return
	}
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	x0, y0 = maxf(x0, b.clip.x0), maxf(y0, b.clip.y0)
	x1, y1 = minf(x1, b.clip.x1), minf(y1, b.clip.y1)
	if x1 <= x0 || y1 <= y0 {
		return
	}
	ya, yb := int(math.Floor(float64(y0))), int(math.Floor(float64(y1)))
	opaque := p.A >= 0.999 && b.shade == nil && b.clipRad <= 0
	r, g, bl := clamp8(p.R*255), clamp8(p.G*255), clamp8(p.B*255)
	for y := ya; y <= yb && y < b.h; y++ {
		if y < 0 {
			continue
		}
		top, bot := float32(y), float32(y+1)
		if bot <= y0 || top >= y1 {
			continue
		}
		cov := minf(minf(bot, y1)-maxf(top, y0), 1)
		if opaque && cov >= 0.999 {
			// 整行不透明且两端落在像素边界时走填充快路径。
			if x0 == float32(int(math.Floor(float64(x0)))) && x1 == float32(int(math.Floor(float64(x1)))) {
				b.fillSpan(y, int(x0), int(x1), r, g, bl, 255)
				continue
			}
			ia, ib := int(math.Floor(float64(x0))), int(math.Floor(float64(x1)))
			if ia+1 < ib {
				b.blend(ia, y, p, float32(ia+1)-x0)
				b.fillSpan(y, ia+1, ib, r, g, bl, 255)
				b.blend(ib, y, p, x1-float32(ib))
				continue
			}
		}
		b.hspan(y, x0, x1, p, cov)
	}
}

// strokeRect 描边矩形（边线以中心线内缩宽度的一半）。
func (b *surfaceBuf) strokeRect(x0, y0, x1, y1, width float32, p gpu.Paint) {
	if width <= 0 || p.A <= 0 {
		return
	}
	hw := width / 2
	lx, rx := x0+hw, x1-hw
	ty, by := y0+hw, y1-hw
	if rx < lx || by < ty {
		b.fillRect(x0, y0, x1, y1, p)
		return
	}
	b.fillRect(x0, y0, x1, ty, p)
	b.fillRect(x0, by, x1, y1, p)
	b.fillRect(x0, ty, lx, by, p)
	b.fillRect(rx, ty, x1, by, p)
}

// sAbs 绝对值（包内没有 float32 版本，避免与 chart 的光栅辅助函数重名）。
func sAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// sdRoundRect 圆角矩形有符号距离（中心 + 半宽 + 圆角半径）。
func sdRoundRect(px, py, cx, cy, hx, hy, r float32) float32 {
	qx := sAbs(px-cx) - (hx - r)
	qy := sAbs(py-cy) - (hy - r)
	return sHypot(maxf(qx, 0), maxf(qy, 0)) + minf(maxf(qx, qy), 0) - r
}

// roundFill 圆角矩形填充（rad <= 0 等价于普通矩形，但保持 SDF 抗锯齿质量）。
func (b *surfaceBuf) roundFill(x0, y0, x1, y1, rad float32, p gpu.Paint) {
	if p.A <= 0 {
		return
	}
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	if w, h := x1-x0, y1-y0; w <= 0 || h <= 0 {
		return
	} else if rad <= 0 {
		b.fillRect(x0, y0, x1, y1, p)
		return
	} else if hw, hh := w/2, h/2; rad > minf(hw, hh) {
		rad = minf(hw, hh)
	}
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hx, hy := (x1-x0)/2, (y1-y0)/2
	// 快路径：不透明纯色 + 无圆角裁剪时，直边区域（占面积 95%+）用批量填充，
	// 只有四个 rad×rad 角块才逐像素算 SDF。等价结果，但省掉几乎全部 SDF 计算。
	if p.A >= 0.999 && b.shade == nil && b.clipRad <= 0 && rad >= 0.5 {
		b.fillRect(x0+rad, y0, x1-rad, y1, p) // 竖直腰身（上下贯通）
		b.fillRect(x0, y0+rad, x0+rad, y1-rad, p)
		b.fillRect(x1-rad, y0+rad, x1, y1-rad, p)
		b.roundCorner(x0, y0, x0+rad, y0+rad, cx, cy, hx, hy, rad, p)
		b.roundCorner(x1-rad, y0, x1, y0+rad, cx, cy, hx, hy, rad, p)
		b.roundCorner(x0, y1-rad, x0+rad, y1, cx, cy, hx, hy, rad, p)
		b.roundCorner(x1-rad, y1-rad, x1, y1, cx, cy, hx, hy, rad, p)
		return
	}
	// 循环范围先与裁剪求交（局部帧时只跑脏区内的像素）。
	cxs, cys, cxe, cye := b.clipPix()
	ys, ye := int(math.Floor(float64(y0)))-1, int(math.Ceil(float64(y1)))
	if ys < cys {
		ys = cys
	}
	if ye > cye {
		ye = cye
	}
	xs, xe := int(math.Floor(float64(x0)))-1, int(math.Ceil(float64(x1)))
	if xs < cxs {
		xs = cxs
	}
	if xe > cxe {
		xe = cxe
	}
	for y := ys; y <= ye; y++ {
		py := float32(y) + 0.5
		for x := xs; x <= xe; x++ {
			px := float32(x) + 0.5
			if cov := 0.5 - sdRoundRect(px, py, cx, cy, hx, hy, rad); cov > 0 {
				b.blendFast(x, y, minf(cov, 1), p)
			}
		}
	}
}

// roundCorner 只对一个 rad×rad 角块逐像素算圆角 SDF（抗锯齿带）。
// 直边区域已由 roundFill 用 fillRect 批量填过，这里只补角，成本与卡片面积无关。
func (b *surfaceBuf) roundCorner(x0, y0, x1, y1, cx, cy, hx, hy, rad float32, p gpu.Paint) {
	if x1 <= x0 || y1 <= y0 {
		return
	}
	cxs, cys, cxe, cye := b.clipPix()
	ys, ye := int(math.Floor(float64(y0)))-1, int(math.Ceil(float64(y1)))
	if ys < cys {
		ys = cys
	}
	if ye > cye {
		ye = cye
	}
	if ys < 0 {
		ys = 0
	}
	if ye >= b.h {
		ye = b.h - 1
	}
	xs, xe := int(math.Floor(float64(x0)))-1, int(math.Ceil(float64(x1)))
	if xs < cxs {
		xs = cxs
	}
	if xe > cxe {
		xe = cxe
	}
	if xs < 0 {
		xs = 0
	}
	if xe >= b.w {
		xe = b.w - 1
	}
	for y := ys; y <= ye; y++ {
		py := float32(y) + 0.5
		for x := xs; x <= xe; x++ {
			px := float32(x) + 0.5
			if cov := 0.5 - sdRoundRect(px, py, cx, cy, hx, hy, rad); cov > 0 {
				b.blendFast(x, y, minf(cov, 1), p)
			}
		}
	}
}

// strokeRound 圆角矩形描边。
func (b *surfaceBuf) strokeRound(x0, y0, x1, y1, rad, width float32, p gpu.Paint) {
	if p.A <= 0 || width <= 0 {
		return
	}
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	hw := width / 2
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hx, hy := (x1-x0)/2-hw, (y1-y0)/2-hw
	if hx < 0 || hy < 0 {
		return
	}
	if rad > minf(hx, hy) {
		rad = minf(hx, hy)
	}
	if rad < 0 {
		rad = 0
	}
	cxs, cys, cxe, cye := b.clipPix()
	ys, ye := int(math.Floor(float64(y0)))-1, int(math.Ceil(float64(y1)))
	if ys < cys {
		ys = cys
	}
	if ye > cye {
		ye = cye
	}
	xs, xe := int(math.Floor(float64(x0)))-1, int(math.Ceil(float64(x1)))
	if xs < cxs {
		xs = cxs
	}
	if xe > cxe {
		xe = cxe
	}
	// 描边只落在环带上：中部行（dy <= hy-rad）的有效像素仅左右两条竖带，
	// 逐行收敛到这两段，省掉整行中间的大片空算；上下边与圆角行保持全宽。
	for y := ys; y <= ye; y++ {
		py := float32(y) + 0.5
		if dy := sAbs(py - cy); dy <= hy-rad {
			b.strokeRow(y, int(math.Floor(float64(cx-hx-hw)))-1, int(math.Ceil(float64(cx-hx+hw)))+1, cx, cy, hx, hy, rad, hw, p)
			b.strokeRow(y, int(math.Floor(float64(cx+hx-hw)))-1, int(math.Ceil(float64(cx+hx+hw)))+1, cx, cy, hx, hy, rad, hw, p)
			continue
		}
		b.strokeRow(y, xs, xe, cx, cy, hx, hy, rad, hw, p)
	}
}

// strokeRow 在 y 行的 [xs, xe] 区间画描边（区间再与裁剪求交）。
func (b *surfaceBuf) strokeRow(y, xs, xe int, cx, cy, hx, hy, rad, hw float32, p gpu.Paint) {
	if xs > xe || y < 0 || y >= b.h {
		return
	}
	cxs, _, cxe, _ := b.clipPix()
	if xs < cxs {
		xs = cxs
	}
	if xe > cxe {
		xe = cxe
	}
	if xs < 0 {
		xs = 0
	}
	if xe >= b.w {
		xe = b.w - 1
	}
	if xs > xe {
		return
	}
	py := float32(y) + 0.5
	for x := xs; x <= xe; x++ {
		px := float32(x) + 0.5
		d := sAbs(sdRoundRect(px, py, cx, cy, hx, hy, rad)) - hw
		if cov := 0.5 - d; cov > 0 {
			b.blendFast(x, y, minf(cov, 1), p)
		}
	}
}

// sHypot 距离快速版（math.Hypot 的溢出保护对像素级距离是纯开销）。
func sHypot(a, b float32) float32 { return float32(math.Sqrt(float64(a*a + b*b))) }

// segDist 点到线段距离。
func segDist(px, py, x0, y0, x1, y1 float32) float32 {
	dx, dy := x1-x0, y1-y0
	l2 := dx*dx + dy*dy
	if l2 <= 1e-9 {
		return sHypot(px-x0, py-y0)
	}
	t := ((px-x0)*dx + (py-y0)*dy) / l2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return sHypot(px-(x0+dx*t), py-(y0+dy*t))
}

// lineThin 1px 线（Wu 式抗锯齿）：主轴逐列步进，次轴按小数覆盖率分配给相邻两像素，
// 全程只有乘加、没有 sqrt，是波形 / 折线 / 网格这类高频细线的主路径。
func (b *surfaceBuf) lineThin(x0, y0, x1, y1 float32, p gpu.Paint) {
	// 主轴选 x 或 y，保证步进方向单调。
	steep := sAbs(y1-y0) > sAbs(x1-x0)
	if steep {
		x0, y0 = y0, x0
		x1, y1 = y1, x1
	}
	if x0 > x1 {
		x0, x1 = x1, x0
		y0, y1 = y1, y0
	}
	span := x1 - x0
	if span <= 0 {
		b.blend(int(math.Floor(float64(x0))), int(math.Floor(float64(y0))), p, 1)
		return
	}
	slope := (y1 - y0) / span
	xa := int(math.Floor(float64(x0)))
	xb := int(math.Ceil(float64(x1)))
	for x := xa; x < xb; x++ {
		// 该列中心对应的次轴坐标与小数部分。
		yc := y0 + slope*(float32(x)+0.5-x0)
		iy := int(math.Floor(float64(yc)))
		f := yc - float32(iy)
		if steep {
			b.blend(iy, x, p, 1-f)
			if f > 0 {
				b.blend(iy+1, x, p, f)
			}
			continue
		}
		b.blend(x, iy, p, 1-f)
		if f > 0 {
			b.blend(x, iy+1, p, f)
		}
	}
}

// line 线段（width 为线宽，圆头）。细线（≤ 1.5px）走 Wu 式主轴步进（无 sqrt），
// 粗线走逐行带内 SDF 遍历。
func (b *surfaceBuf) line(x0, y0, x1, y1, width float32, p gpu.Paint) {
	if p.A <= 0 || width <= 0 {
		return
	}
	if width <= 1.5 {
		b.lineThin(x0, y0, x1, y1, p)
		return
	}
	hw := width / 2
	pad := hw + 1
	minY, maxY := minf(y0, y1)-pad, maxf(y0, y1)+pad
	ya := int(math.Floor(float64(maxf(minY, b.clip.y0))))
	yb := int(math.Ceil(float64(minf(maxY, b.clip.y1))))
	if yb < ya {
		return
	}
	dx, dy := x1-x0, y1-y0
	flat := sAbs(dy) < 1e-6
	for y := ya; y <= yb; y++ {
		py := float32(y) + 0.5
		var tA, tB float32
		if flat {
			tA, tB = 0, 1
		} else {
			tA = (float32(y) - pad - y0) / dy
			tB = (float32(y+1) + pad - y0) / dy
			if tA > tB {
				tA, tB = tB, tA
			}
			if tA < 0 {
				tA = 0
			}
			if tB > 1 {
				tB = 1
			}
			if tB < 0 || tA > 1 {
				continue
			}
		}
		xa, xb := x0+dx*tA, x0+dx*tB
		if xa > xb {
			xa, xb = xb, xa
		}
		xa = maxf(xa-pad, b.clip.x0)
		xb = minf(xb+pad, b.clip.x1)
		if xb < xa {
			continue
		}
		for x := int(math.Floor(float64(xa))); x <= int(math.Ceil(float64(xb))); x++ {
			px := float32(x) + 0.5
			if cov := hw + 0.5 - segDist(px, py, x0, y0, x1, y1); cov > 0 {
				b.blendFast(x, y, minf(cov, 1), p)
			}
		}
	}
}

// disc 实心圆。
func (b *surfaceBuf) disc(cx, cy, r float32, p gpu.Paint) {
	if p.A <= 0 || r <= 0 {
		return
	}
	b.discMask(cx, cy, r, p, false, 0, 0, 0)
}

// ring 圆环（r 为半径，width 为环宽，居中于半径）。
func (b *surfaceBuf) ring(cx, cy, r, width float32, p gpu.Paint) {
	if p.A <= 0 || r <= 0 || width <= 0 {
		return
	}
	b.discMask(cx, cy, r, p, true, width, 0, 0)
}

// arc 圆弧（a0 起始角、sweep 扫过角度，单位弧度）。
func (b *surfaceBuf) arc(cx, cy, r, width, a0, sweep float32, p gpu.Paint) {
	if p.A <= 0 || r <= 0 || width <= 0 || sweep <= 0 {
		return
	}
	b.discMask(cx, cy, r, p, true, width, a0, sweep)
}

// discMask 圆 / 圆环 / 圆弧共用的 SDF 遍历。stroke=true 时 d = |dist-r| - width/2；
// sweep > 0 时只画从 a0 起 sweep 弧度的扇区（0 弧度指向右侧、顺时针为正）。
func (b *surfaceBuf) discMask(cx, cy, r float32, p gpu.Paint, stroke bool, width, a0, sweep float32) {
	hw := width / 2
	rr := r + hw + 1
	if !stroke {
		rr = r + 1
	}
	xa, xb := maxf(cx-rr, b.clip.x0), minf(cx+rr, b.clip.x1)
	ya, yb := maxf(cy-rr, b.clip.y0), minf(cy+rr, b.clip.y1)
	xlo, xhi := int(math.Floor(float64(xa))), int(math.Ceil(float64(xb)))
	// 圆环内部空心的内半径：stroke 时内孔像素直接跳过（不必逐像素算 SDF）。
	inner := float32(0)
	if stroke {
		if in := r - hw - 1; in > 0 {
			inner = in
		}
	}
	for y := int(math.Floor(float64(ya))); y <= int(math.Ceil(float64(yb))); y++ {
		py := float32(y) + 0.5
		dy := py - cy
		// 本行与圆的实际相交范围（半弦长）：圆外的大片方框面积根本不进循环，
		// 每行只算一次 sqrt。
		reach := rr*rr - dy*dy
		if reach <= 0 {
			continue
		}
		half := float32(math.Sqrt(float64(reach)))
		x0 := int(math.Floor(float64(cx - half)))
		x1 := int(math.Ceil(float64(cx + half)))
		if x0 < xlo {
			x0 = xlo
		}
		if x1 > xhi {
			x1 = xhi
		}
		// 内孔在该行的 x 区间（区间内全部跳过）。
		ix0, ix1 := 1, 0
		if inner > 0 {
			if ireach := inner*inner - dy*dy; ireach > 0 {
				ih := float32(math.Sqrt(float64(ireach)))
				ix0, ix1 = int(math.Ceil(float64(cx-ih))), int(math.Floor(float64(cx+ih)))
			}
		}
		for x := x0; x <= x1; x++ {
			if x >= ix0 && x <= ix1 {
				continue
			}
			px := float32(x) + 0.5
			dx := px - cx
			d := sHypot(dx, dy)
			var cov float32
			if stroke {
				cov = 0.5 - (sAbs(d-r) - hw)
			} else {
				cov = 0.5 - (d - r)
			}
			if cov <= 0 {
				continue
			}
			if sweep > 0 {
				cov = minf(cov, arcCoverage(dx, dy, d, a0, sweep))
				if cov <= 0 {
					continue
				}
			}
			b.blendFast(x, y, minf(cov, 1), p)
		}
	}
}

// arcCoverage 角度扇区的覆盖率（边缘按弧长换算成像素做羽化）。
func arcCoverage(dx, dy, d, a0, sweep float32) float32 {
	if sweep >= 2*math.Pi {
		return 1
	}
	if d <= 1e-6 {
		return 1
	}
	theta := float32(math.Atan2(float64(dy), float64(dx))) - a0
	// 归一到 [0,2π)
	const twoPi = 2 * math.Pi
	theta = float32(math.Mod(float64(theta), twoPi))
	if theta < 0 {
		theta += twoPi
	}
	if theta > sweep {
		// 扇区外：到最近边界的像素距离越大越透明。
		gap := minf(theta-sweep, twoPi-theta) * maxf(d, 1)
		return minf(maxf(0.5-gap, 0), 1)
	}
	gap := minf(sweep-theta, theta) * maxf(d, 1)
	return minf(maxf(gap+0.5, 0), 1)
}

// fillPoly 实心多边形（4 行子样本累积覆盖率，再一次性混合）。
func (b *surfaceBuf) fillPoly(pts []SurfacePoint, p gpu.Paint) {
	n := len(pts)
	if n < 3 || p.A <= 0 {
		return
	}
	minY, maxY := pts[0].Y, pts[0].Y
	minX, maxX := pts[0].X, pts[0].X
	for _, q := range pts[1:] {
		minY, maxY = minf(minY, q.Y), maxf(maxY, q.Y)
		minX, maxX = minf(minX, q.X), maxf(maxX, q.X)
	}
	y0 := int(math.Floor(float64(maxf(minY, b.clip.y0))))
	y1 := int(math.Ceil(float64(minf(maxY, b.clip.y1))))
	xi0 := int(math.Floor(float64(maxf(minX, b.clip.x0))))
	xi1 := int(math.Ceil(float64(minf(maxX, b.clip.x1))))
	if xi1 <= xi0 {
		return
	}
	// 每行的覆盖率累加表：子样本单独混合会让同一像素被叠加 4 次（alpha 偏低），
	// 必须先累加覆盖率再一次性混合。
	// 复用缓冲：避免每帧为覆盖率表分配（波形 / 面积图每帧都调）。
	if cap(b.polyCov) < xi1-xi0+2 {
		b.polyCov = make([]float32, xi1-xi0+2)
	}
	cov := b.polyCov[:xi1-xi0+2]
	xs := b.polyXs[:0]
	const sub = 4
	for y := y0; y < y1; y++ {
		for i := range cov {
			cov[i] = 0
		}
		any := false
		for s := 0; s < sub; s++ {
			sy := float32(y) + (float32(s)+0.5)/sub
			xs = xs[:0]
			for i := 0; i < n; i++ {
				a := pts[i]
				c := pts[(i+1)%n]
				if (a.Y <= sy) == (c.Y <= sy) {
					continue
				}
				xs = append(xs, a.X+(sy-a.Y)/(c.Y-a.Y)*(c.X-a.X))
			}
			if len(xs) < 2 {
				continue
			}
			sortF32(xs)
			for k := 0; k+1 < len(xs); k += 2 {
				if b.addSpanCov(cov, xi0, xs[k], xs[k+1], float32(1)/sub) {
					any = true
				}
			}
		}
		if !any {
			continue
		}
		for x := xi0; x <= xi1; x++ {
			if c := cov[x-xi0]; c > 0 {
				b.blend(x, y, p, minf(c, 1))
			}
		}
	}
}

// addSpanCov 把 [xa,xb) 的覆盖率累加进本行（两端按小数部分分配）。
func (b *surfaceBuf) addSpanCov(cov []float32, base int, xa, xb float32, c float32) bool {
	xa = maxf(xa, b.clip.x0)
	xb = minf(xb, b.clip.x1)
	if xb <= xa {
		return false
	}
	ia := int(math.Floor(float64(xa)))
	ib := int(math.Floor(float64(xb)))
	if ia == ib {
		if ia >= base && ia-base < len(cov) {
			cov[ia-base] += (xb - xa) * c
			return true
		}
		return false
	}
	if ia >= base && ia-base < len(cov) {
		cov[ia-base] += (float32(ia+1) - xa) * c
	}
	for x := ia + 1; x < ib; x++ {
		if x-base >= 0 && x-base < len(cov) {
			cov[x-base] += c
		}
	}
	if ib >= base && ib-base < len(cov) {
		cov[ib-base] += (xb - float32(ib)) * c
	}
	return true
}

// fillPaths 填充多条子路径（子路径各自独立填充：不支持挖洞语义）。
func (b *surfaceBuf) fillPaths(subs [][]SurfacePoint, p gpu.Paint) {
	for _, sp := range subs {
		if len(sp) >= 3 {
			b.fillPoly(sp, p)
		}
	}
}

// addSpanCov 把 [xa,xb) 的覆盖率累加进本行（两端按小数部分分配）。

// strokePoly 折线 / 多边形描边。
func (b *surfaceBuf) strokePoly(pts []SurfacePoint, width float32, closed bool, p gpu.Paint) {
	if len(pts) < 2 || p.A <= 0 || width <= 0 {
		return
	}
	for i := 0; i+1 < len(pts); i++ {
		b.line(pts[i].X, pts[i].Y, pts[i+1].X, pts[i+1].Y, width, p)
	}
	if closed {
		b.line(pts[len(pts)-1].X, pts[len(pts)-1].Y, pts[0].X, pts[0].Y, width, p)
	}
}

// drawImage 把 img 的 src 区域（源像素坐标）绘制到 dst（设备像素）。
func (b *surfaceBuf) drawImage(img image.Image, dst surfaceClip, src surfaceClip, opacity float32, smooth bool) {
	if img == nil || opacity <= 0 {
		return
	}
	bd := img.Bounds()
	if src.x1 <= src.x0 || src.y1 <= src.y0 {
		src = surfaceClip{float32(bd.Min.X), float32(bd.Min.Y), float32(bd.Dx()), float32(bd.Dy())}
	}
	dw, dh := dst.x1-dst.x0, dst.y1-dst.y0
	sw, sh := src.x1-src.x0, src.y1-src.y0
	if dw <= 0 || dh <= 0 || sw <= 0 || sh <= 0 {
		return
	}
	xa, xb := maxf(dst.x0, b.clip.x0), minf(dst.x1, b.clip.x1)
	ya, yb := maxf(dst.y0, b.clip.y0), minf(dst.y1, b.clip.y1)
	if xb <= xa || yb <= ya {
		return
	}
	// 采样器：nearest 走逐像素直读，smooth 走双线性。
	var sample func(sx, sy float32) (float32, float32, float32, float32)
	if smooth {
		sample = func(sx, sy float32) (float32, float32, float32, float32) { return surfaceTexelSmooth(img, sx, sy) }
	} else {
		sample = func(sx, sy float32) (float32, float32, float32, float32) {
			return surfaceTexel(img, int(sx), int(sy))
		}
	}
	baseX, baseY := float32(bd.Min.X), float32(bd.Min.Y)
	// 逐行采样：把一行写成一个闭包，串行/并行两路共用同一份像素逻辑。
	row := func(y int) {
		cy := float32(y) + 0.5
		if cy < ya || cy >= yb {
			return
		}
		sy := baseY + src.y0 + (cy-dst.y0)/dh*sh
		for x := int(math.Floor(float64(xa))); x <= int(math.Ceil(float64(xb))); x++ {
			cx := float32(x) + 0.5
			if cx < xa || cx >= xb {
				continue
			}
			sx := baseX + src.x0 + (cx-dst.x0)/dw*sw
			r, g, bl, a := sample(sx, sy)
			if a <= 0 {
				continue
			}
			b.blend(x, y, gpu.Paint{R: r, G: g, B: bl, A: a * opacity}, 1)
		}
	}
	y0 := int(math.Floor(float64(ya)))
	y1 := int(math.Ceil(float64(yb))) + 1
	if b.par && y1-y0 >= surfaceParMinRows && (xb-xa)*(yb-ya) >= surfaceParMinPixels {
		b.eachRowPar(y0, y1, row)
		return
	}
	for y := y0; y < y1; y++ {
		row(y)
	}
}

// 并行光栅阈值：太小的图开了反而更慢（goroutine 调度比采样还贵）。
const (
	surfaceParMinPixels float32 = 96 * 96
	surfaceParMinRows            = 24
	surfaceParMaxWorkers         = 8
)

// eachRowPar 把 [y0, y1) 按行切给多个 goroutine：每行只写自己的像素，互不重叠。
func (b *surfaceBuf) eachRowPar(y0, y1 int, row func(int)) {
	workers := runtime.GOMAXPROCS(0)
	if workers > surfaceParMaxWorkers {
		workers = surfaceParMaxWorkers
	}
	if workers < 2 || y1-y0 < surfaceParMinRows {
		for y := y0; y < y1; y++ {
			row(y)
		}
		return
	}
	chunk := (y1 - y0 + workers - 1) / workers
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		a := y0 + w*chunk
		end := a + chunk
		if a >= y1 {
			break
		}
		if end > y1 {
			end = y1
		}
		wg.Add(1)
		go func(a, end int) {
			defer wg.Done()
			for y := a; y < end; y++ {
				row(y)
			}
		}(a, end)
	}
	wg.Wait()
}

// surfaceTexel 取源像素（直通道 0..1）：*image.RGBA 为预乘，需还原。
func surfaceTexel(img image.Image, x, y int) (float32, float32, float32, float32) {
	bd := img.Bounds()
	if !(image.Point{X: x, Y: y}).In(bd) {
		return 0, 0, 0, 0
	}
	switch im := img.(type) {
	case *image.NRGBA:
		i := im.PixOffset(x, y)
		a := float32(im.Pix[i+3]) / 255
		if a <= 0 {
			return 0, 0, 0, 0
		}
		return float32(im.Pix[i]) / 255, float32(im.Pix[i+1]) / 255, float32(im.Pix[i+2]) / 255, a
	case *image.RGBA:
		i := im.PixOffset(x, y)
		a := float32(im.Pix[i+3]) / 255
		if a <= 0 {
			return 0, 0, 0, 0
		}
		k := 1 / (a * 255)
		return minf(float32(im.Pix[i])*k, 1), minf(float32(im.Pix[i+1])*k, 1), minf(float32(im.Pix[i+2])*k, 1), a
	}
	r, g, bl, a := img.At(x, y).RGBA()
	if a == 0 {
		return 0, 0, 0, 0
	}
	f := 1 / float32(a)
	return minf(float32(r)*f, 1), minf(float32(g)*f, 1), minf(float32(bl)*f, 1), float32(a) / 65535
}

// surfaceTexelSmooth 双线性采样源像素（float 源坐标，直通道）。
func surfaceTexelSmooth(img image.Image, x, y float32) (float32, float32, float32, float32) {
	fx, fy := float32(math.Floor(float64(x))), float32(math.Floor(float64(y)))
	tx, ty := x-fx, y-fy
	x0, y0 := int(fx), int(fy)
	r00, g00, b00, a00 := surfacePremul(img, x0, y0)
	r10, g10, b10, a10 := surfacePremul(img, x0+1, y0)
	r01, g01, b01, a01 := surfacePremul(img, x0, y0+1)
	r11, g11, b11, a11 := surfacePremul(img, x0+1, y0+1)
	mix := func(v00, v10, v01, v11 float32) float32 {
		top := v00 + (v10-v00)*tx
		bot := v01 + (v11-v01)*tx
		return top + (bot-top)*ty
	}
	a := mix(a00, a10, a01, a11)
	if a <= 0 {
		return 0, 0, 0, 0
	}
	inv := 1 / a
	return minf(mix(r00, r10, r01, r11)*inv, 1), minf(mix(g00, g10, g01, g11)*inv, 1),
		minf(mix(b00, b10, b01, b11)*inv, 1), a
}

// surfacePremul 取源像素的预乘颜色（混合用）。
func surfacePremul(img image.Image, x, y int) (float32, float32, float32, float32) {
	r, g, b, a := surfaceTexel(img, x, y)
	return r * a, g * a, b * a, a
}

// text 在 (x,y)（左上角，设备像素）按排版规则绘制字符串。
// maxW > 0 时折行；lineH <= 0 时用字体行高；align: 0 左 1 中 2 右。
func (b *surfaceBuf) text(x, y float32, str string, f *text.Font, p gpu.Paint, maxW, lineH float32, align int, ellipsis bool) {
	if f == nil || str == "" || p.A <= 0 {
		return
	}
	sc := f.Scale()
	if sc <= 0 {
		sc = 1
	}
	if lineH <= 0 {
		lineH = f.LineHeight * sc
	}
	if lineH <= 0 {
		lineH = f.Size * sc * 1.4
	}
	ascent := f.Ascent * sc
	if ascent <= 0 {
		ascent = f.Size * sc * 0.8
	}
	rows := surfaceLayoutText(str, f, maxW, ellipsis)
	for i, ln := range rows {
		ly := y + float32(i)*lineH
		baseY := ly + ascent
		if baseY < b.clip.y0-2*lineH || baseY-lineH > b.clip.y1+lineH {
			continue
		}
		x0 := x
		if maxW > 0 {
			switch align {
			case 1:
				x0 = x + (maxW-ln.w)/2
			case 2:
				x0 = x + maxW - ln.w
			}
		} else if align == 1 && i == 0 {
			x0 = x - ln.w/2
		} else if align == 2 && i == 0 {
			x0 = x - ln.w
		}
		b.textLine(x0, baseY, ln.rs, f, p, sc)
	}
}

// textLine 画一整行字形（pen 从 x 开始，baseY 为基线）。
func (b *surfaceBuf) textLine(x, baseY float32, rs []rune, f *text.Font, p gpu.Paint, sc float32) {
	dim := f.AtlasSize
	if dim <= 0 || len(f.Atlas) < dim*dim {
		return
	}
	pen := x
	for _, r := range rs {
		g := f.GlyphFor(r)
		if g == nil {
			continue
		}
		if !g.Valid || g.Color || g.W <= 0 || g.H <= 0 {
			pen += g.Advance
			continue
		}
		bw, bh := int(g.W), int(g.H)
		gx0 := int(math.Floor(float64(pen + g.Left)))
		gy0 := int(math.Floor(float64(baseY + g.Top)))
		ax := int(math.Round(float64(g.U0) * float64(dim)))
		ay := dim - int(math.Round(float64(g.V1)*float64(dim)))
		for dy := 0; dy < bh; dy++ {
			y := gy0 + dy
			if y < 0 || y >= b.h {
				continue
			}
			row := dim - 1 - (ay + dy)
			if row < 0 || row >= dim {
				continue
			}
			base := row * dim
			for dx := 0; dx < bw; dx++ {
				axx := ax + dx
				if axx < 0 || axx >= dim {
					continue
				}
				if cov := float32(f.Atlas[base+axx]); cov > 0 {
					b.blend(gx0+dx, y, p, minf(cov/255, 1))
				}
			}
		}
		pen += g.Advance
	}
	_ = sc
}
