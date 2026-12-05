// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

// surfacedemo 演示 ui.Surface：立即模式 CPU 绘制组件。
//
//	go run ./cmd/surfacedemo
//
// 每帧在 CPU 上把网格 / 正弦波 / 圆 / 文字画进一块 RGBA 缓冲，
// 只有真正改动过的矩形会被增量上传成纹理，静止画面零光栅零上传。
package main

import (
	"fmt"
	"math"

	"github.com/2252688138/Guis/ui"
)

const (
	w = 720
	h = 360
)

var (
	surf = ui.NewSurface("demo", ui.SurfaceOptions{W: w, H: h, BG: "#0b1220"})
	t    float32
)

func main() {
	surf.Animate(true) // 开启逐帧重绘
	surf.OnFrame(draw)

	ui.SetEntry(func() (ui.Options, func() *ui.Node) {
		return ui.Options{
			Title:  "Surface · CPU 立即模式绘制",
			Width:  780,
			Height: 480,
		}, view
	})
	ui.Main()
}

func view() *ui.Node {
	return ui.Column(
		ui.Text("ui.Surface：CPU 逐帧绘制 + 脏矩形增量上传").St(ui.St().Text(14, 700, "#e6edf7")),
		ui.SurfaceNode(surf, *ui.St().W(w).H(h)),
		ui.Text("网格静止、波形与圆每秒变化 → 只有变化区域重新光栅并上传").St(ui.St().Text(12, 400, "#8b97ab")),
	).St(ui.St().BgC("#0f1626").Padding(16).GapOf(12))
}

// draw 每帧绘制：网格 + 正弦波 + 运动圆 + 文字 HUD。
func draw(s *ui.Surface, dt float32) {
	t += dt
	s.Clear("#0b1220") // 与背景同色 → 不放大脏区

	for x := 0; x <= w; x += 40 {
		s.Line(float32(x), 0, float32(x), h, 1, "#16233a")
	}
	for y := 0; y <= h; y += 40 {
		s.Line(0, float32(y), w, float32(y), 1, "#16233a")
	}

	pts := make([]ui.SurfacePoint, 0, 181)
	for i := 0; i <= 180; i++ {
		x := float32(i) * 4
		y := h/2 + 90*float32(math.Sin(float64(t*2+float32(i)/30)))
		pts = append(pts, ui.SurfacePoint{X: x, Y: y})
	}
	s.Polyline(pts, 2, "#4c8dff")

	cx := w/2 + 260*float32(math.Cos(float64(t)))
	cy := h/2 + 120*float32(math.Sin(float64(t*1.7)))
	s.Circle(cx, cy, 26, 2, "#22c55e33", "#22c55e")

	st := s.Stats()
	s.Text(12, 10, "CPU Surface · 立即模式", ui.SurfaceTextStyle{Color: "#e2e8f0"})
	s.Text(12, 32, fmt.Sprintf("光栅帧 %d · 上传 %d 次 / %d 字节 · 最近一帧 %v",
		st.Rasters, st.Uploads, st.UploadBytes, st.LastRaster), ui.SurfaceTextStyle{Color: "#7f8ea3"})
}
