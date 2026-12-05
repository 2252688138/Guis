// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/2252688138/Guis/internal/gpu"
	"github.com/2252688138/Guis/internal/text"
)

// newTriSurface 造一块干净的绘制面（w×h，透明底）。
func newTriSurface(w, h int) *Surface {
	return NewSurface("extra", SurfaceOptions{W: w, H: h, BG: "#00000000"})
}

func surfRect(s *Surface, r RectF, c color.RGBA) {
	s.FillRect(r, hexOf(gpu.RGBA(c.R, c.G, c.B, c.A)))
}

// TestSurfaceLinearGradient 线性渐变：左红右蓝。
func TestSurfaceLinearGradient(t *testing.T) {
	s := newTriSurface(40, 10)
	s.FillRectGrad(Rect(0, 0, 40, 10), LinearGradient(0, 0, 40, 0, Stop(0, "#ff0000"), Stop(1, "#0000ff")))
	lr, _, lb, la := spx(s, 1, 5)
	rr, _, rb, ra := spx(s, 38, 5)
	if la == 0 || ra == 0 {
		t.Fatalf("渐变应不透明，得到 a=%d/%d", la, ra)
	}
	if lr <= lb {
		t.Fatalf("左端应偏红，得到 r=%d b=%d", lr, lb)
	}
	if rr >= rb {
		t.Fatalf("右端应偏蓝，得到 r=%d b=%d", rr, rb)
	}
}

// TestSurfaceRadialGradient 径向渐变：中心红、边缘蓝。
func TestSurfaceRadialGradient(t *testing.T) {
	s := newTriSurface(40, 40)
	s.FillCircleGrad(20, 20, 20, RadialGradient(20, 20, 20, Stop(0, "#ff0000"), Stop(1, "#0000ff")))
	cr, _, cb, ca := spx(s, 20, 20)
	if ca == 0 {
		t.Fatal("径向渐变中心应有像素")
	}
	if cr <= cb {
		t.Fatalf("中心应偏红，得到 r=%d b=%d", cr, cb)
	}
}

// TestSurfaceShadow 软阴影：矩形外侧出现半透明像素。
func TestSurfaceShadow(t *testing.T) {
	s := newTriSurface(40, 40)
	s.Shadow(Rect(10, 10, 20, 20), 4, 6, 0, 0, "#00000099")
	if _, _, _, a := spx(s, 20, 20); a == 0 {
		t.Fatal("阴影内部应有像素")
	}
	if _, _, _, a := spx(s, 0, 0); a != 0 {
		t.Fatalf("阴影范围外不应有像素，得到 a=%d", a)
	}
}

// TestSurfaceClipRound 圆角裁剪：角被裁掉，中心保留。
func TestSurfaceClipRound(t *testing.T) {
	s := newTriSurface(40, 40)
	s.ClipRound(Rect(0, 0, 40, 40), 12, func() {
		surfRect(s, Rect(0, 0, 40, 40), color.RGBA{255, 0, 0, 255})
	})
	if _, _, _, a := spx(s, 0, 0); a != 0 {
		t.Fatalf("圆角处应被裁掉，得到 a=%d", a)
	}
	if r, _, _, a := spx(s, 20, 20); r != 255 || a != 255 {
		t.Fatalf("中心应保留红色，得到 r=%d a=%d", r, a)
	}
}

// TestSurfaceBlur 区域模糊：单点被扩散。
func TestSurfaceBlur(t *testing.T) {
	s := newTriSurface(21, 21)
	surfRect(s, Rect(10, 10, 1, 1), color.RGBA{255, 255, 255, 255})
	s.Blur(Rect(0, 0, 21, 21), 2)
	if _, _, _, a := spx(s, 12, 10); a == 0 {
		t.Fatal("模糊后相邻像素应被点亮")
	}
}

// TestSurfaceTransformTranslate 平移：矩形整体右移。
func TestSurfaceTransformTranslate(t *testing.T) {
	s := newTriSurface(30, 20)
	s.Push()
	s.Translate(10, 4)
	surfRect(s, Rect(0, 0, 6, 6), color.RGBA{0, 255, 0, 255})
	s.Pop()
	if _, _, _, a := spx(s, 2, 2); a != 0 {
		t.Fatal("平移后原位置应为空")
	}
	if _, g, _, a := spx(s, 12, 6); g != 255 || a != 255 {
		t.Fatalf("平移后目标位置应为绿色，得到 g=%d a=%d", g, a)
	}
}

// TestSurfaceTransformRotate 旋转：竖条转成横条。
func TestSurfaceTransformRotate(t *testing.T) {
	s := newTriSurface(40, 40)
	s.Push()
	s.Rotate(90, 20, 20)
	// 旋转前是 (18,4)-(22,36) 的竖条；顺时针 90° 后变成横向长条
	surfRect(s, Rect(18, 4, 4, 32), color.RGBA{0, 0, 255, 255})
	s.Pop()
	if _, _, b, a := spx(s, 20, 20); b != 255 || a != 255 {
		t.Fatalf("旋转后中心应有颜色，得到 b=%d a=%d", b, a)
	}
	if _, _, _, a := spx(s, 20, 3); a != 0 {
		t.Fatal("旋转后原顶部应为空")
	}
	if _, _, _, a := spx(s, 34, 20); a == 0 {
		t.Fatal("旋转后右侧应有像素")
	}
}

// TestSurfaceTransformPushPopIdentity Push/Pop 不成变换时不能改变结果。
func TestSurfaceTransformPushPopIdentity(t *testing.T) {
	s := newTriSurface(40, 20)
	s.Push()
	s.Pop()
	surfRect(s, Rect(4, 4, 6, 6), color.RGBA{0, 200, 255, 255})
	if _, g, _, a := spx(s, 6, 6); g != 200 || a != 255 {
		t.Fatalf("Push/Pop 后应仍在原位置绘制，得到 g=%d a=%d", g, a)
	}
	if _, _, _, a := spx(s, 0, 0); a != 0 {
		t.Fatal("Push/Pop 后不应把内容画到原点")
	}
	// 多次 Push 嵌套 + 中间变换，Pop 完后回到恒等
	s.Push()
	s.Translate(10, 0)
	s.Push()
	s.Rotate(30, 20, 10)
	s.Pop()
	s.Pop()
	surfRect(s, Rect(20, 10, 6, 6), color.RGBA{255, 0, 255, 255})
	if r, _, _, a := spx(s, 22, 12); r != 255 || a != 255 {
		t.Fatalf("嵌套 Push/Pop 后应回到恒等，得到 r=%d a=%d", r, a)
	}
}

// TestSurfaceLayer 离屏图层：子面内容贴回父面。
func TestSurfaceLayer(t *testing.T) {
	s := newTriSurface(30, 30)
	l := s.Layer("l1", 10, 10)
	l.BeginFrame()
	surfRect(l, Rect(0, 0, 10, 10), color.RGBA{255, 128, 0, 255})
	l.EndFrame()
	s.DrawLayer(l, Rect(5, 5, 20, 20), SurfaceImageOpt{})
	if r, g, _, a := spx(s, 10, 10); a != 255 || r < 200 || g < 100 {
		t.Fatalf("图层应贴到父面，得到 r=%d g=%d a=%d", r, g, a)
	}
	if same := s.Layer("l1", 10, 10); same != l {
		t.Fatal("同 key 同尺寸应复用同一图层")
	}
}

// TestSurfaceNinePatch 九宫格：四角不拉伸。
func TestSurfaceNinePatch(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			c := color.RGBA{0, 0, 0, 255}
			switch {
			case x < 2 && y < 2:
				c = color.RGBA{255, 0, 0, 255}
			case x >= 2 && y < 2:
				c = color.RGBA{0, 255, 0, 255}
			case x < 2 && y >= 2:
				c = color.RGBA{0, 0, 255, 255}
			default:
				c = color.RGBA{255, 255, 0, 255}
			}
			img.Set(x, y, c)
		}
	}
	s := newTriSurface(40, 40)
	s.NinePatch(img, Rect(0, 0, 40, 40), Inset(2, 2, 2, 2), SurfaceImageOpt{})
	if r, g, b, a := spx(s, 1, 1); a == 0 || r == 0 || g != 0 || b != 0 {
		t.Fatalf("左上角应保持源图红色，得到 r=%d g=%d b=%d a=%d", r, g, b, a)
	}
	if r, g, b, _ := spx(s, 38, 1); g == 0 || r != 0 || b != 0 {
		t.Fatalf("右上角应保持源图绿色，得到 r=%d g=%d b=%d", r, g, b)
	}
}

// TestSurfaceMeasureTextAndEllipsis 文字测量 + 省略号。
func TestSurfaceMeasureTextAndEllipsis(t *testing.T) {
	f := text.NewFont("", 16, 400, 1)
	s := newTriSurface(120, 40)
	s.SetFont(f)
	full := "abcdefghijklmnopqrstuvwxyz"
	w1, h1 := s.MeasureText(full, SurfaceTextStyle{})
	if w1 <= 0 || h1 <= 0 {
		t.Fatalf("测量应有正尺寸，得到 %v×%v", w1, h1)
	}
	w2, h2 := s.MeasureText(full, SurfaceTextStyle{MaxW: 40, Ellipsis: true})
	if w2 <= 0 || w2 > 40.5 {
		t.Fatalf("省略号宽度应不超过 MaxW，得到 %v", w2)
	}
	if h2 <= 0 {
		t.Fatalf("行高应为正，得到 %v", h2)
	}
	s.OnFrame(func(s *Surface, _ float32) {
		s.Text(2, 2, full, SurfaceTextStyle{Font: f, Color: "#ffffff", MaxW: 40, Ellipsis: true})
	})
	s.frame()
	hasPixel := false
	for _, v := range s.Pixels() {
		if v != 0 {
			hasPixel = true
			break
		}
	}
	if !hasPixel {
		t.Fatal("省略号文本应画出像素")
	}
}

// TestSurfaceDash 虚线：线段上出现空隙。
func TestSurfaceDash(t *testing.T) {
	s := newTriSurface(40, 11)
	s.SetDash(4, 4)
	s.Line(0, 5, 40, 5, 1, "#ffffff")
	on, off := 0, 0
	for x := 0; x < 40; x++ {
		if _, _, _, a := spx(s, x, 5); a > 0 {
			on++
		} else {
			off++
		}
	}
	if on == 0 || off == 0 {
		t.Fatalf("虚线应有实/空交替，得到 on=%d off=%d", on, off)
	}
	s.SetDash()
	s.Line(0, 9, 40, 9, 1, "#ffffff")
	for x := 0; x < 40; x++ {
		if _, _, _, a := spx(s, x, 9); a == 0 {
			t.Fatalf("恢复实线后 x=%d 应有像素", x)
		}
	}
}

// TestSurfaceHit 命中测试：默认整面 + 自定义形状。
func TestSurfaceHit(t *testing.T) {
	s := newTriSurface(40, 40)
	if !s.Hit(10, 10) || s.Hit(-1, 10) {
		t.Fatal("默认应整块命中（越界不算）")
	}
	s.HitShape(func(x, y float32) bool {
		dx, dy := x-20, y-20
		return math.Hypot(float64(dx), float64(dy)) <= 10
	})
	if !s.Hit(20, 20) || s.Hit(2, 2) {
		t.Fatal("自定义形状应只在圆内命中")
	}
	var got SurfacePoint
	s.OnClick(func(p SurfacePoint) { got = p })
	n := SurfaceNode(s)
	n.Style.Width, n.Style.Height = 40, 40
	s.setView(40, 40, 0, 0)
	s.syncInput(n)
	if n.OnClickAt == nil {
		t.Fatal("面内点击回调应桥接到节点")
	}
	n.OnClickAt(20, 20)
	if got.X != 20 || got.Y != 20 {
		t.Fatalf("点击坐标应换算为画布坐标，得到 %+v", got)
	}
	n.OnClickAt(2, 2)
	if got.X != 20 || got.Y != 20 {
		t.Fatal("命中形状外不应触发点击")
	}
}

// TestSurfaceWidgets 控件库：六种控件都能画出像素（且重复绘制不 panic）。
func TestSurfaceWidgets(t *testing.T) {
	f := text.NewFont("", 14, 400, 1)
	s := newTriSurface(240, 240)
	s.SetFont(f)
	s.OnFrame(func(s *Surface, dt float32) {
		s.Clear("#00000000")
		g := &SurfaceGauge{Value: 62, Max: 100, SubText: "CPU"}
		g.Draw(s, SurfacePoint{X: 60, Y: 60}, 40)
		sp := &SurfaceSparkline{Values: []float64{1, 4, 2, 8, 5, 9, 3}, Fill: "#4c8dff33"}
		sp.Draw(s, Rect(110, 20, 110, 60))
		bs := &SurfaceBars{Values: []float64{3, 7, 5}, Labels: []string{"a", "b", "c"}}
		bs.Draw(s, Rect(110, 100, 110, 60))
		rd := &SurfaceRadar{Axes: []string{"A", "B", "C", "D", "E"}, Series: [][]float64{{3, 5, 2, 8, 6}}}
		rd.Draw(s, SurfacePoint{X: 60, Y: 170}, 40)
		wv := &SurfaceWave{Cap: 32, Fill: "#22d3ee33"}
		for i := 0; i < 40; i++ {
			wv.Push(float32(math.Sin(float64(i) / 3)))
		}
		wv.Draw(s, Rect(0, 215, 240, 24))
		ps := &SurfaceParticles{Count: 16}
		ps.Update(dt, 60, 60)
		ps.Draw(s, Rect(170, 165, 60, 60))
	})
	s.frame()
	s.frame()
	filled := 0
	for i := 3; i < len(s.Pixels()); i += 4 {
		if s.Pixels()[i] != 0 {
			filled++
		}
	}
	if filled == 0 {
		t.Fatal("控件库应画出内容")
	}
}
