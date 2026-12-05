// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// 临时预览工具：设置 C3PNG=<目录> 时把四种 3D 图表光栅结果导出成 PNG，用于目视验收。

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestChart3DPreviewPNG(t *testing.T) {
	dir := os.Getenv("C3PNG")
	if dir == "" {
		t.Skip("未设置 C3PNG")
	}
	kinds := []Chart3DKind{Chart3DBars, Chart3DSurface, Chart3DScatter, Chart3DLine}
	for i, k := range kinds {
		c := testChart3D(k)
		lg := c.layout3D(testChart3DRect(), 1)
		w, h := int(lg.plot.W), int(lg.plot.H)
		pix := c.raster3D(w, h, lg)
		if pix == nil {
			t.Fatalf("第 %d 个图表光栅为空", i)
		}
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for p := 0; p+3 < len(pix); p += 4 {
			a := float32(pix[p+3]) / 255
			img.Pix[p] = uint8(float32(pix[p])*a + 255*(1-a))
			img.Pix[p+1] = uint8(float32(pix[p+1])*a + 255*(1-a))
			img.Pix[p+2] = uint8(float32(pix[p+2])*a + 255*(1-a))
			img.Pix[p+3] = 255
		}
		name := filepath.Join(dir, "chart3d_"+strconv.Itoa(i)+".png")
		f, err := os.Create(name)
		if err != nil {
			t.Fatalf("创建 %s 失败: %v", name, err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("写入 %s 失败: %v", name, err)
		}
		f.Close()
		t.Logf("已导出 %s (%dx%d)", name, w, h)
	}
}
