// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package main

import (
	"testing"

	"github.com/2252688138/Guis/ui"
)

// TestAllPagesRender 十四个分类页全部离屏渲染一遍：不 panic、有像素产出、
// 且画面不是纯底色（说明页面内容真的画上去了）。
//
// 肉眼检查：SAVE_SHOT=1 go test ./cmd/galleryCPU -run TestAllPagesRender -v
func TestAllPagesRender(t *testing.T) {
	for i := range navItems {
		it := navItems[i]
		s := ui.NewSurface("gallerycpu-"+it.ID, ui.SurfaceOptions{W: 1166, H: 766, BG: "#0b1220"})
		a := newApp()
		g = a
		a.surf = s
		a.w, a.h = 1166, 766
		a.page, a.lastPage = i, i

		s.BeginFrame()
		a.draw()
		s.EndFrame()

		px := s.Pixels()
		if len(px) == 0 {
			t.Fatalf("%s: 没有像素输出", it.ID)
		}
		// 统计不同像素数：页面画了卡片 / 文字后一定远大于 1。
		uniq := map[uint32]bool{}
		for j := 0; j+3 < len(px); j += 4 {
			v := uint32(px[j])<<24 | uint32(px[j+1])<<16 | uint32(px[j+2])<<8 | uint32(px[j+3])
			uniq[v] = true
			if len(uniq) > 64 {
				break
			}
		}
		if len(uniq) <= 2 {
			t.Fatalf("%s: 画面几乎没有内容（%d 种像素）", it.ID, len(uniq))
		}
		if pageContentH <= 0 {
			t.Fatalf("%s: 内容高未结算（pageContentH=%.1f）", it.ID, pageContentH)
		}
	}
}

// TestNavItemsMatchGallery navItems 与 cmd/gallery 的 Cases 一一对应（ID 顺序一致）。
func TestNavItemsMatchGallery(t *testing.T) {
	want := []string{
		"basic", "form", "list", "media", "layout", "charts", "anim",
		"text", "system", "office", "icons", "code", "net", "term",
	}
	if len(navItems) != len(want) {
		t.Fatalf("页数不一致：%d != %d", len(navItems), len(want))
	}
	for i, id := range want {
		if navItems[i].ID != id {
			t.Fatalf("第 %d 页 ID 不一致：%s != %s", i, navItems[i].ID, id)
		}
	}
}
