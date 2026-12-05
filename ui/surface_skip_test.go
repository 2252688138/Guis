// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "testing"

// TestSurfaceSkipFrame 跳过帧不改像素、不产生脏区，且不污染后续帧的裁剪。
func TestSurfaceSkipFrame(t *testing.T) {
	s := NewSurface("skip", SurfaceOptions{W: 64, H: 64, BG: "#000000"})
	red := func(s *Surface, _ float32) { s.FillRect(RectF{X: 0, Y: 0, W: 64, H: 64}, "#ff0000") }
	s.OnFrame(red)
	s.frame()
	if r, _, _, _ := pixAt(s, 10, 10); r != 255 {
		t.Fatalf("首帧应为红，得到 r=%d", r)
	}

	// 跳过帧：帧回调里画绿也不该落像素，且不产生脏区。
	s.OnFrame(func(s *Surface, _ float32) {
		s.FillRect(RectF{X: 0, Y: 0, W: 64, H: 64}, "#00ff00")
	})
	s.OnInvalidate(func(s *Surface, _ float32) (float32, float32, float32, float32, bool) {
		s.SkipFrame()
		return 0, 0, 0, 0, false
	})
	s.frame()
	if r, g, _, _ := pixAt(s, 10, 10); r != 255 || g != 0 {
		t.Fatalf("跳过帧不应改动像素，得到 r=%d g=%d", r, g)
	}
	if s.upValid {
		t.Fatal("跳过帧不应产生脏区")
	}

	// 之后恢复正常帧：裁剪不能残留空区域，像素要能更新。
	s.OnInvalidate(nil)
	s.OnFrame(func(s *Surface, _ float32) {
		s.FillRect(RectF{X: 0, Y: 0, W: 64, H: 64}, "#00ff00")
	})
	s.frame()
	if r, g, _, _ := pixAt(s, 10, 10); g != 255 || r != 0 {
		t.Fatalf("跳过帧后应能恢复整幅绘制，得到 r=%d g=%d", r, g)
	}
	// 局部帧同样要能恢复。
	s.OnFrame(func(s *Surface, _ float32) {
		s.FillRect(RectF{X: 0, Y: 0, W: 64, H: 64}, "#0000ff")
	})
	s.OnInvalidate(func(*Surface, float32) (float32, float32, float32, float32, bool) {
		return 10, 10, 20, 20, true
	})
	s.frame()
	if _, _, b, _ := pixAt(s, 20, 20); b != 255 {
		t.Fatal("局部帧应能更新脏区像素")
	}
}
