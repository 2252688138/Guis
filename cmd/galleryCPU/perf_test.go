// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package main

import (
	"testing"

	"github.com/2252688138/Guis/ui"
)

// benchApp 造一个离屏 Surface + 应用状态（不起窗口，纯 CPU 光栅基准）。
func benchApp(b *testing.B, page int) (*app, *ui.Surface) {
	b.Helper()
	s := ui.NewSurface("bench", ui.SurfaceOptions{W: 1166, H: 766, BG: "#0b1220"})
	a := newApp()
	g = a
	a.surf = s
	a.w, a.h = 1166, 766
	a.page, a.lastPage = page, page
	return a, s
}

// benchDraw 反复整窗重画（= 上屏时的默认行为）。
func benchDraw(b *testing.B, page int) {
	a, s := benchApp(b, page)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.t += 1.0 / 60
		s.BeginFrame()
		a.draw()
		s.EndFrame()
	}
	b.ReportMetric(float64(s.Stats().LastRaster.Nanoseconds())/1e6, "ms/frame")
}

// BenchmarkGCPUAnimFull 动画页整窗重画。
func BenchmarkGCPUAnimFull(b *testing.B) { benchDraw(b, 2) }

// BenchmarkGCPUAnimLocal 动画页 + 局部失效（只声明卡片区域为脏）。
func BenchmarkGCPUAnimLocal(b *testing.B) {
	a, s := benchApp(b, 2)
	// 四张动画卡片所在的内容区（逻辑像素）。
	s.OnInvalidate(func(*ui.Surface, float32) (float32, float32, float32, float32, bool) {
		return 250, 130, 900, 600, true
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.t += 1.0 / 60
		s.BeginFrame()
		a.draw()
		s.EndFrame()
	}
	b.ReportMetric(float64(s.Stats().LastRaster.Nanoseconds())/1e6, "ms/frame")
}

// BenchmarkGCPUChartsFull 图表页整窗重画。
func BenchmarkGCPUChartsFull(b *testing.B) { benchDraw(b, 1) }

// BenchmarkGCPUBasicFull 基础控件页整窗重画。
func BenchmarkGCPUBasicFull(b *testing.B) { benchDraw(b, 0) }
