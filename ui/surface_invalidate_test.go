// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"testing"
	"time"
)

// pixAt 取缓冲某像素的 RGBA。
func pixAt(s *Surface, x, y int) (r, g, b, a byte) {
	i := (y*s.buf.w + x) << 2
	return s.buf.pix[i], s.buf.pix[i+1], s.buf.pix[i+2], s.buf.pix[i+3]
}

// TestSurfaceInvalidateRegion 局部帧只重画脏区，区域外保留上一帧内容。
func TestSurfaceInvalidateRegion(t *testing.T) {
	s := NewSurface("inv", SurfaceOptions{W: 200, H: 100, BG: "#000000"})
	// 首帧整幅铺红。
	s.OnFrame(func(s *Surface, _ float32) {
		s.FillRect(RectF{X: 0, Y: 0, W: 200, H: 100}, "#ff0000")
	})
	s.frame()
	if r, _, _, _ := pixAt(s, 10, 10); r != 255 {
		t.Fatalf("首帧应整幅铺红，得到 r=%d", r)
	}

	// 之后只声明中间 20×20 为脏：业务仍全量绘制，但只有脏区真正光栅。
	s.OnFrame(func(s *Surface, _ float32) {
		s.FillRect(RectF{X: 0, Y: 0, W: 200, H: 100}, "#0000ff")
	})
	s.OnInvalidate(func(*Surface, float32) (float32, float32, float32, float32, bool) {
		return 90, 40, 20, 20, true
	})
	before := time.Now()
	s.frame()
	rast := time.Since(before)

	// 脏区内变蓝，脏区外仍是红。
	if r, _, b, _ := pixAt(s, 100, 50); b != 255 || r != 0 {
		t.Fatalf("脏区内应为蓝色，得到 r=%d b=%d", r, b)
	}
	if r, _, b, _ := pixAt(s, 10, 10); r != 255 || b != 0 {
		t.Fatalf("脏区外应保留红色，得到 r=%d b=%d", r, b)
	}
	// 脏区（= 下一帧要上传的矩形）应收敛到脏区，而不是整幅。
	if !s.upValid {
		t.Fatalf("局部帧产生了绘制，应有待上传脏区")
	}
	if w, h := s.uploaded[2]-s.uploaded[0], s.uploaded[3]-s.uploaded[1]; w <= 0 || w > 30 || h <= 0 || h > 30 {
		t.Fatalf("脏区应收敛到 ~20×20，得到 %+v（rast=%v）", s.uploaded, rast)
	}
	if s.Invalidating() {
		t.Fatal("帧结束后 Validating 应复位")
	}
}

// TestSurfaceInvalidateThenFull 局部帧之后回到整幅帧：整幅擦除，不留叠影。
func TestSurfaceInvalidateThenFull(t *testing.T) {
	s := NewSurface("inv2", SurfaceOptions{W: 64, H: 64, BG: "#000000"})
	s.OnFrame(func(s *Surface, _ float32) {
		s.FillRect(RectF{X: 0, Y: 0, W: 64, H: 64}, "#ffffff")
	})
	s.frame()

	// 局部帧：只在左上 8×8 画黑。
	s.OnFrame(func(s *Surface, _ float32) {
		s.FillRect(RectF{X: 0, Y: 0, W: 8, H: 8}, "#000000")
	})
	s.OnInvalidate(func(*Surface, float32) (float32, float32, float32, float32, bool) {
		return 0, 0, 8, 8, true
	})
	s.frame()
	if r, _, _, _ := pixAt(s, 2, 2); r != 0 {
		t.Fatalf("局部帧内应为黑，得到 r=%d", r)
	}
	if r, _, _, _ := pixAt(s, 40, 40); r != 255 {
		t.Fatalf("局部帧外应保持白，得到 r=%d", r)
	}

	// 回到整幅帧：半透明叠加不会逐帧累积（整幅擦除后重画）。
	s.OnInvalidate(nil)
	s.OnFrame(func(s *Surface, _ float32) {
		s.FillRect(RectF{X: 0, Y: 0, W: 64, H: 64}, "#808080")
	})
	s.frame()
	s.frame()
	if r, _, _, _ := pixAt(s, 40, 40); r < 120 || r > 136 {
		t.Fatalf("整幅帧应不累积叠影，得到 r=%d", r)
	}
}
