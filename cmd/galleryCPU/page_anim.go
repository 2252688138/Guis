// guis — galleryCPU：组件动画页（对标 cmd/gallery 的 anim）
// 出场 / 呼吸 / 漂浮 / 抖动 / 弹跳：同一块 Surface，只靠每帧重算参数。

package main

import (
	"math"

	"github.com/2252688138/Guis/ui"
)

// 动画页状态。
var (
	anPlay          = true
	anSpeed float32 = 1
)

// pageAnim 第 7 页：组件动画。
func (a *app) pageAnim(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("组件动画", "出场动画 / 呼吸 / 漂浮 / 抖动 / 弹跳：任意图元都能绑效果，整块内容一起动")

	// 动画开关 + 速度
	row := g.row(40)
	cx.SwitchRow("an.play", "持续动画", "关闭后本页完全静止（CPU 占用归零）", ui.Rect(row.X, row.Y, 260, 34), &anPlay)
	cx.TextIn(ui.Rect(row.X+290, row.Y+8, 60, 18), "速度", 11.5, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Slider("an.speed", ui.Rect(row.X+340, row.Y+6, minF(200, row.W-360), 22), &anSpeed, 0.2, 2)

	t := a.t * anSpeed
	cols := g.cols(3, 150)

	// ---- 出场：缩放 + 透明度 ----
	in := cx.Card(cols[0], "出场动画", "scale 0.6 → 1 + 淡入，循环演示")
	k := 0.62 + 0.38*animSin(t, 1.4)
	bw := (in.W - 20) * 0.6 * k
	bh := 44 * k
	br := ui.Rect(in.X+(in.W-bw)/2, in.Y+30+(44-bh)/2, bw, bh)
	cx.S.FillRoundRect(br, 10, fx(p.accent, 0.35+0.5*k))
	cx.TextMid(br, "入场", 11, 600, "#ffffff")

	// ---- 呼吸：透明度 + 阴影 ----
	in = cx.Card(cols[1], "呼吸效果", "透明度 0.35 → 1，4 秒一轮")
	v := animSin(t, 1.6)
	rr := ui.Rect(in.X+8, in.Y+16, in.W-16, 74)
	cx.S.Shadow(rr, 12, 10+16*v, 0, 4, "rgba(0,0,0,0.26)")
	cx.S.FillRoundRect(rr, 12, fx(p.accent2, 0.25+0.65*v))
	cx.TextMid(rr, "呼吸", 12, 600, "#ffffff")

	// ---- 漂浮：上下位移 ----
	in = cx.Card(cols[2], "漂浮效果", "Y 轴 ±8px，正弦往复")
	fy := in.Y + 30 + (animSin(t, 2.2)-0.5)*16
	fr := ui.Rect(in.X+10, fy, in.W-20, 52)
	cx.S.FillRoundRect(fr, 10, fx(p.ok, 0.28))
	cx.TextMid(fr, "漂浮", 12, 600, p.ok)

	// ---- 抖动 / 弹跳 / 旋转 ----
	cols = g.cols(3, 140)
	in = cx.Card(cols[0], "抖动", "X 轴高频小幅度位移")
	sh := ui.Rect(in.X+10+float32(math.Sin(float64(t*22)))*5, in.Y+30, in.W-20, 46)
	cx.S.FillRoundRect(sh, 10, fx(p.warn, 0.3))
	cx.TextMid(sh, "抖动", 12, 600, p.warn)

	in = cx.Card(cols[1], "弹跳", "二次曲线下落 + 落地回弹")
	bp := animSin(t, 3.0)
	hy := in.Y + 26 + (1-bp)*34
	bx := ui.Rect(in.X+10, hy, in.W-20, 40)
	cx.S.FillRoundRect(bx, 20, fx(p.danger, 0.32))
	cx.TextMid(bx, "弹跳", 12, 600, p.danger)
	cx.S.FillRect(ui.Rect(in.X+16, in.Y+96, in.W-32, 1), fx(p.border, 0.9))

	in = cx.Card(cols[2], "旋转", "角度线性递增（360° 取模）")
	rad := minF(in.W*0.22, 40)
	a.surf.Arc(in.X+in.W/2, in.Y+62, rad, 8, t*140, t*140+270, p.accent2)
	a.surf.StrokeCircle(in.X+in.W/2, in.Y+62, rad, 1, fx(p.border, 0.8))
	cx.TextIn(ui.Rect(in.X, in.Y+108, in.W, 16), "Arc 逐像素光栅", 10.5, 400, p.muted, ui.SurfaceAlignCenter)

	// ---- 粒子 / 波形 / 骨架屏 ----
	cols = g.cols(3, 160)
	in = cx.Card(cols[0], "粒子", "上百个粒子的位置每帧重算")
	a.particles(p, ui.Rect(in.X, in.Y, in.W, 96), p.accent)

	in = cx.Card(cols[1], "波形", "滚动电平条")
	a.waveChart(p, ui.Rect(in.X, in.Y+20, in.W, 56), a.series(48, t*2, 0.5, 0.42), p.accent2)

	in = cx.Card(cols[2], "骨架屏", "占位条呼吸闪烁，内容到位后替换")
	a.skeleton(p, ui.Rect(in.X, in.Y+6, in.W, 84))

	// 本页持续动画：始终要求下一帧。
	if anPlay {
		a.dirty = true
	}
	g.end()
}
