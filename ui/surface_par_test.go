// guis — Surface 并行光栅回归：开 / 关两路像素必须逐字节一致。

package ui

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

// testParImage 造一张带半透明的测试图（覆盖 AC 通道，便于验证混合）。
func testParImage() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 64; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(x * 4), G: uint8(y * 5), B: uint8((x + y) * 2), A: uint8(120 + (x*3+y*7)%136),
			})
		}
	}
	return img
}

// drawParScene 画一帧混合场景：底 + 缩放图（平滑/最近邻）+ 圆角块 + 文字。
func drawParScene(s *Surface, img *image.NRGBA) {
	s.BeginFrame()
	s.FillRect(Rect(0, 0, 640, 480), "#101820")
	s.Image(img, Rect(20, 20, 400, 300), SurfaceImageOpt{Smooth: true})
	s.Image(img, Rect(120, 120, 200, 200), SurfaceImageOpt{})
	s.Image(img, Rect(400, 40, 180, 120), SurfaceImageOpt{Opacity: 0.35, Smooth: true})
	s.FillRoundRect(Rect(30, 340, 240, 60), 12, "#4c8dff")
	s.Text(24, 400, "并行光栅一致性", SurfaceTextStyle{Color: "#ffffff"})
	s.EndFrame()
}

// TestParallelRasterMatchesSerial 并行与串行像素完全一致。
func TestParallelRasterMatchesSerial(t *testing.T) {
	img := testParImage()
	mk := func(key string, par bool) *Surface {
		s := NewSurface(key, SurfaceOptions{W: 640, H: 480, Scale: 1, BG: "#101820"})
		return s.SetParallelRaster(par)
	}
	a := mk("par-off", false)
	b := mk("par-on", true)
	drawParScene(a, img)
	drawParScene(b, img)

	pa, pb := a.Pixels(), b.Pixels()
	if len(pa) == 0 || len(pb) != len(pa) {
		t.Fatalf("像素长度不一致: %d / %d", len(pa), len(pb))
	}
	if !bytes.Equal(pa, pb) {
		diff := 0
		for i := range pa {
			if pa[i] != pb[i] {
				diff++
			}
		}
		t.Fatalf("并行光栅与串行不一致：%d / %d 字节不同", diff, len(pa))
	}
}

// TestParallelRasterSmallImageSame 小图不触发并行路径，结果同样一致。
func TestParallelRasterSmallImageSame(t *testing.T) {
	img := testParImage()
	a := NewSurface("small-off", SurfaceOptions{W: 200, H: 160, Scale: 1, BG: "#000000"})
	b := NewSurface("small-on", SurfaceOptions{W: 200, H: 160, Scale: 1, BG: "#000000"})
	b.SetParallelRaster(true)
	for _, s := range []*Surface{a, b} {
		s.BeginFrame()
		s.Image(img, Rect(10, 10, 32, 24), SurfaceImageOpt{})
		s.EndFrame()
	}
	if !bytes.Equal(a.Pixels(), b.Pixels()) {
		t.Fatal("小图并行开关改变了输出")
	}
}

// TestParallelRasterToggle 开关可随时切换且立即生效。
func TestParallelRasterToggle(t *testing.T) {
	s := NewSurface("toggle", SurfaceOptions{W: 320, H: 240, Scale: 1})
	if s.ParallelRaster() {
		t.Fatal("默认应关闭")
	}
	s.SetParallelRaster(true)
	if !s.ParallelRaster() || s.buf == nil || !s.buf.par {
		t.Fatal("打开后缓冲未同步")
	}
	s.SetParallelRaster(false)
	if s.ParallelRaster() || s.buf.par {
		t.Fatal("关闭后缓冲未同步")
	}
}
