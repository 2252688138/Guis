// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"image"
	"image/color"
	"testing"

	"github.com/2252688138/Guis/internal/text"
)

// spx 取 Surface 设备像素。
func spx(s *Surface, x, y int) (r, g, b, a byte) {
	w, _ := s.DeviceSize()
	return pxAt(s.Pixels(), w, x, y)
}

// TestSurfaceFillRect 基本填充 + 清屏。
func TestSurfaceFillRect(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 20, H: 10, BG: "#000000"})
	draw := true
	s.OnFrame(func(s *Surface, _ float32) {
		s.Clear("#000000")
		if draw {
			s.FillRect(Rect(2, 2, 6, 4), "#ff0000")
		}
	})
	s.frame()
	if r, g, b, a := spx(s, 3, 3); r != 255 || g != 0 || b != 0 || a != 255 {
		t.Fatalf("矩形内部应为纯红，得到 r=%d g=%d b=%d a=%d", r, g, b, a)
	}
	if _, _, _, a := spx(s, 0, 0); a != 0 {
		t.Fatalf("矩形外应为透明（背景只在擦除时生效），得到 a=%d", a)
	}
	// 第二帧：不再画任何东西 → 上一帧的红色被擦回背景
	draw = false
	s.frame()
	if r, g, b, a := spx(s, 3, 3); r != 0 || g != 0 || b != 0 || a != 255 {
		t.Fatalf("背景擦除后应为不透明黑，得到 r=%d g=%d b=%d a=%d", r, g, b, a)
	}
}

// TestSurfaceClearWhole 直接 Clear 指定颜色。
func TestSurfaceClearWhole(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 8, H: 8})
	s.Clear("#123456")
	if r, g, b, a := spx(s, 4, 4); r != 0x12 || g != 0x34 || b != 0x56 || a != 255 {
		t.Fatalf("Clear 应为 #123456，得到 %02x%02x%02x%02x", r, g, b, a)
	}
}

// TestSurfaceClip 裁剪区外不得着色。
func TestSurfaceClip(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 10, H: 10})
	s.Clip(Rect(0, 0, 5, 5), func() {
		s.FillRect(Rect(0, 0, 10, 10), "#00ff00")
	})
	if _, g, _, a := spx(s, 2, 2); g != 255 || a != 255 {
		t.Fatalf("裁剪区内应为绿，得到 g=%d a=%d", g, a)
	}
	if _, _, _, a := spx(s, 8, 8); a != 0 {
		t.Fatalf("裁剪区外应为透明，得到 a=%d", a)
	}
}

// TestSurfaceShapes 圆 / 圆环 / 线段 / 圆角矩形。
func TestSurfaceShapes(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 60, H: 60})
	s.FillCircle(20, 20, 15, "#ffffff")
	if _, _, _, a := spx(s, 20, 20); a != 255 {
		t.Fatalf("圆心应为不透明，得到 a=%d", a)
	}
	if _, _, _, a := spx(s, 20, 2); a != 0 {
		t.Fatalf("圆外应为透明，得到 a=%d", a)
	}
	s.Ring(20, 20, 15, 3, "#000000")
	if _, _, _, a := spx(s, 20, 5); a != 255 {
		t.Fatalf("环上应为不透明，得到 a=%d", a)
	}
	s.Line(40, 5, 55, 5, 4, "#ffffff")
	if _, _, _, a := spx(s, 50, 5); a != 255 {
		t.Fatalf("线段上应为不透明，得到 a=%d", a)
	}
	s.FillRoundRect(Rect(40, 30, 16, 16), 6, "#ffffff")
	if _, _, _, a := spx(s, 48, 38); a != 255 {
		t.Fatalf("圆角矩形内部应为不透明，得到 a=%d", a)
	}
	if _, _, _, a := spx(s, 40, 30); a != 0 {
		t.Fatalf("圆角处应为透明，得到 a=%d", a)
	}
}

// TestSurfaceArc 圆弧只画扇区。
func TestSurfaceArc(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 40, H: 40})
	s.Arc(20, 20, 14, 4, 0, 1.2, "#ffffff") // 右上方向
	if _, _, _, a := spx(s, 33, 20); a != 255 {
		t.Fatalf("0 弧度处应有弧线，得到 a=%d", a)
	}
	if _, _, _, a := spx(s, 7, 20); a != 0 {
		t.Fatalf("π 弧度处不应有弧线，得到 a=%d", a)
	}
}

// TestSurfacePolygonAndPath 多边形与路径填充。
func TestSurfacePolygonAndPath(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 40, H: 40})
	s.FillPolygon([]SurfacePoint{{20, 4}, {4, 34}, {36, 34}}, "#ffffff")
	if _, _, _, a := spx(s, 20, 28); a != 255 {
		t.Fatalf("三角形内部应为不透明，得到 a=%d", a)
	}
	if _, _, _, a := spx(s, 4, 4); a != 0 {
		t.Fatalf("三角形外应为透明，得到 a=%d", a)
	}
	s2 := NewSurface("t2", SurfaceOptions{W: 40, H: 40})
	s2.Path(func(p *SurfacePath) {
		p.MoveTo(4, 4)
		p.QuadTo(20, 0, 36, 4)
		p.LineTo(36, 30)
		p.LineTo(4, 30)
		p.Close()
	}, SurfacePathOpt{Fill: "#ffffff"})
	if _, _, _, a := spx(s2, 20, 20); a != 255 {
		t.Fatalf("路径内部应为不透明，得到 a=%d", a)
	}
}

// TestSurfaceImage 图片绘制（NRGBA 直通道 + 缩放）。
func TestSurfaceImage(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	img.SetNRGBA(1, 0, color.NRGBA{G: 255, A: 255})
	img.SetNRGBA(0, 1, color.NRGBA{B: 255, A: 255})
	img.SetNRGBA(1, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	s := NewSurface("t", SurfaceOptions{W: 8, H: 8})
	s.Image(img, Rect(0, 0, 8, 8), SurfaceImageOpt{})
	if r, _, _, a := spx(s, 1, 1); r != 255 || a != 255 {
		t.Fatalf("左上应为红，得到 r=%d a=%d", r, a)
	}
	if r, g, b, a := spx(s, 6, 6); r != 255 || g != 255 || b != 255 || a != 255 {
		t.Fatalf("右下应为白，得到 %d,%d,%d,%d", r, g, b, a)
	}
}

// TestSurfaceImageOpacity 图片不透明度。
func TestSurfaceImageOpacity(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	s := NewSurface("t", SurfaceOptions{W: 4, H: 4})
	s.Image(img, Rect(0, 0, 4, 4), SurfaceImageOpt{Opacity: 0.5})
	if _, _, _, a := spx(s, 2, 2); a != 128 && a != 127 {
		t.Fatalf("半透明图片 alpha 应约 128，得到 a=%d", a)
	}
}

// TestSurfaceText CPU 文字光栅（无字体环境自动跳过）。
func TestSurfaceText(t *testing.T) {
	f := text.NewFont("", 16, 400, 1)
	if f == nil || !f.GlyphFor('H').Valid {
		t.Skip("当前环境没有可用字体，跳过 CPU 文字测试")
	}
	s := NewSurface("t", SurfaceOptions{W: 80, H: 26})
	s.Text(2, 2, "HHO", SurfaceTextStyle{Font: f, Color: "#ffffff"})
	dirty := 0
	for _, v := range s.Pixels() {
		if v != 0 {
			dirty++
		}
	}
	if dirty < 40 {
		t.Fatalf("文字应产生明显像素覆盖，实际非零字节 %d", dirty)
	}
}

// TestSurfaceDirtyIncremental 脏矩形只覆盖改动区域。
func TestSurfaceDirtyIncremental(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 200, H: 200, BG: "#000000"})
	s.frame() // 首帧：无绘制
	if s.Rasters() != 0 {
		t.Fatalf("无绘制帧不应光栅，Rasters=%d", s.Rasters())
	}
	s.OnFrame(func(s *Surface, _ float32) {
		s.Clear("#000000")
		s.FillRect(Rect(100, 100, 50, 50), "#ff0000")
	})
	s.frame()
	x0, y0, x1, y1, ok := s.buf.dirtyArea()
	if !ok {
		t.Fatal("有绘制的帧必须产生脏区")
	}
	sub := s.buf.subImage(x0, y0, x1, y1)
	if lim := int(50 * 50 * 4 * 1.2); len(sub) > lim {
		t.Fatalf("脏区应只覆盖绘制的 50×50，上传 %d 字节超过上限 %d", len(sub), lim)
	}
	// 停止绘制：先一帧擦除（脏区≈旧内容），随后完全静止
	s.OnFrame(nil)
	s.frame()
	if _, _, _, _, ok := s.buf.dirtyArea(); !ok {
		t.Fatal("停画后的第一帧应擦除旧内容并标记脏区")
	}
	base := s.Rasters()
	s.frame()
	if s.Rasters() != base {
		t.Fatalf("静止帧不应再光栅，Rasters %d → %d", base, s.Rasters())
	}
	if !s.Dirty().Empty() {
		t.Fatalf("静止帧不应有脏区，得到 %+v", s.Dirty())
	}
}

// TestSurfaceFrames 帧计数必须随帧递增（Frames() 是业务判断首次绘制的依据）。
func TestSurfaceFrames(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 16, H: 16})
	for i := 1; i <= 3; i++ {
		s.frame()
		if got := s.Frames(); got != i {
			t.Fatalf("第 %d 帧后 Frames()=%d，期望 %d", i, got, i)
		}
	}
}

// TestSurfaceStaticNoUpload 静止画面不上传。
func TestSurfaceStaticNoUpload(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 32, H: 32, BG: "#101010"})
	for i := 0; i < 5; i++ {
		s.frame()
	}
	st := s.Stats()
	if st.Uploads != 0 || s.Rasters() != 0 {
		t.Fatalf("静止画面不应光栅/上传，得到 Uploads=%d Rasters=%d", st.Uploads, s.Rasters())
	}
}

// TestSurfaceNode 节点登记与尺寸。
func TestSurfaceNode(t *testing.T) {
	s := NewSurface("hud", SurfaceOptions{W: 120, H: 60})
	n := SurfaceNode(s)
	if n.Kind != KSurface || n.Surface != s || n.Key != "hud" {
		t.Fatalf("节点登记不正确：%+v", n)
	}
	if n.Style.Width != 120 || n.Style.Height != 60 {
		t.Fatalf("默认尺寸应取画布尺寸，得到 %g×%g", n.Style.Width, n.Style.Height)
	}
	// 不显式给尺寸时，布局应回落到画布尺寸（放进纵向容器量高度，横向会被拉伸）。
	raw := &Node{Kind: KSurface, Surface: s}
	Layout(Column(raw), 800, 600, &fontCache{fonts: map[fontKey]*text.Font{}})
	if raw.Frame.H != 60 {
		t.Fatalf("布局默认高度应为 60，得到 %g", raw.Frame.H)
	}
}

// TestSurfaceResize 改尺寸后整幅重传。
func TestSurfaceResize(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 20, H: 20})
	s.FillRect(Rect(0, 0, 5, 5), "#ffffff")
	s.Resize(40, 30)
	if w, h := s.DeviceSize(); w != 40 || h != 30 {
		t.Fatalf("Resize 后设备尺寸应为 40×30，得到 %d×%d", w, h)
	}
	if d := s.Dirty(); d.W != 40 || d.H != 30 {
		t.Fatalf("Resize 后应整幅脏，得到 %+v", d)
	}
}

// TestSurfaceScale 高 DPI 缩放。
func TestSurfaceScale(t *testing.T) {
	s := NewSurface("t", SurfaceOptions{W: 10, H: 10, Scale: 2})
	if w, h := s.DeviceSize(); w != 20 || h != 20 {
		t.Fatalf("Scale=2 时设备尺寸应为 20×20，得到 %d×%d", w, h)
	}
	s.FillRect(Rect(0, 0, 10, 10), "#ffffff")
	if _, _, _, a := spx(s, 19, 19); a != 255 {
		t.Fatalf("逻辑满幅应覆盖整个设备缓冲，得到 a=%d", a)
	}
}
