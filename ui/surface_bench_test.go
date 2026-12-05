// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"testing"

	"github.com/2252688138/Guis/internal/text"
)

// benchSurface 造一块 1920×1080 的绘制面。
func benchSurface(b *testing.B) *Surface {
	b.Helper()
	return NewSurface("bench", SurfaceOptions{W: 1920, H: 1080, BG: "#0b1220"})
}

// BenchmarkSurfaceClearOnly 纯清屏（整幅不透明填充）。
func BenchmarkSurfaceClearOnly(b *testing.B) {
	s := benchSurface(b)
	s.OnFrame(func(s *Surface, _ float32) { s.Clear("#112233") })
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.frame()
	}
	b.ReportMetric(float64(s.Stats().LastRaster.Nanoseconds())/1e6, "ms/frame")
}

// BenchmarkSurfaceScene 1080p 极端场景：清屏 + 2000 条贯穿全屏的 1px 线段 + 100 个字形。
// 注意：这是「像素量远超真实 HUD」的压力场景，用于观察上限（约 2.2M 像素覆盖）。
func BenchmarkSurfaceScene(b *testing.B) {
	s := benchSurface(b)
	f := text.NewFont("", 14, 400, 1)
	const txt = "CPU Surface 立即模式绘制 benchmark 0123456789 ABCDEFGHIJKLMNOPQRSTUVWXYZ abcdefghijklmnopqrstuvwxyz 中文渲染测试"
	s.OnFrame(func(s *Surface, _ float32) {
		s.Clear("#0b1220")
		for i := 0; i < 2000; i++ {
			x := float32(i%1920) + 0.5
			s.Line(x, 0, x+40, 1080, 1, "#4c8dff55")
		}
		for i := 0; i < 10; i++ {
			s.Text(10, float32(20+i*24), txt, SurfaceTextStyle{Font: f, Color: "#e2e8f0"})
		}
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.frame()
	}
	b.ReportMetric(float64(s.Stats().LastRaster.Nanoseconds())/1e6, "ms/frame")
}

// BenchmarkSurfaceHUD 1080p 真实场景：波形（2000 条 30px 短线）+ 100 个字形。
func BenchmarkSurfaceHUD(b *testing.B) {
	s := benchSurface(b)
	f := text.NewFont("", 14, 400, 1)
	const txt = "CPU Surface 立即模式绘制 benchmark 0123456789 ABCDEFGHIJKLMNOPQRSTUVWXYZ abcdefghijklmnopqrstuvwxyz 中文渲染测试"
	s.OnFrame(func(s *Surface, _ float32) {
		s.Clear("#0b1220")
		for i := 0; i < 2000; i++ {
			x := float32(i%960) * 2
			y := float32(200 + (i*37)%600)
			s.Line(x, y, x+30, y+12, 1, "#4c8dff")
		}
		for i := 0; i < 10; i++ {
			s.Text(10, float32(20+i*24), txt, SurfaceTextStyle{Font: f, Color: "#e2e8f0"})
		}
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.frame()
	}
	b.ReportMetric(float64(s.Stats().LastRaster.Nanoseconds())/1e6, "ms/frame")
}

// BenchmarkSurfaceIncremental 局部动画：只在 200×200 区域重绘（脏矩形增量）。
func BenchmarkSurfaceIncremental(b *testing.B) {
	s := benchSurface(b)
	s.Clip(Rect(0, 0, 1920, 1080), func() {})
	n := 0
	s.OnFrame(func(s *Surface, _ float32) {
		n++
		s.Clip(Rect(800, 400, 200, 200), func() {
			s.Clear("#0b1220")
			s.FillCircle(900, 500, 60, "#4c8dff")
			s.Line(800, float32(400+n%200), 1000, float32(400+n%200), 2, "#ffffff")
		})
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.frame()
	}
	b.ReportMetric(float64(s.Stats().LastRaster.Nanoseconds())/1e6, "ms/frame")
}

// BenchmarkSurfaceStatic 静止画面（无绘制调用）应几乎零成本。
func BenchmarkSurfaceStatic(b *testing.B) {
	s := benchSurface(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.frame()
	}
}
