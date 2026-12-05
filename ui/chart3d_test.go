// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"testing"

	"github.com/2252688138/Guis/internal/geom"
)

// testChart3D 造一份两行三列的 3D 图表数据。
func testChart3D(kind Chart3DKind) *Chart3D {
	c := NewChart3D(kind, []string{"Q1", "Q2", "Q3"},
		Series{Name: "北区", Values: []float64{12, 20, 9}, Color: "#4c8dff"},
		Series{Name: "南区", Values: []float64{7, 14, 22}, Color: "#28c76f"},
	)
	c.applyDefaults()
	return c
}

// testChart3DRect 造一个不依赖 App 的节点矩形。
func testChart3DRect() geom.Rect {
	return geom.Rect{X: 0, Y: 0, W: 420, H: 320}
}

// TestChart3DRaster 四种类型都能光栅出可见像素，并带拾取锚点。
func TestChart3DRaster(t *testing.T) {
	for _, kind := range []Chart3DKind{Chart3DBars, Chart3DSurface, Chart3DScatter, Chart3DLine} {
		c := testChart3D(kind)
		lg := c.layout3D(testChart3DRect(), 1)
		if lg.plot.W < 50 || lg.plot.H < 50 {
			t.Fatalf("%v 绘图区过小: %+v", kind, lg.plot)
		}
		pix := c.raster3D(int(lg.plot.W), int(lg.plot.H), lg)
		if pix == nil {
			t.Fatalf("%v 光栅结果为空", kind)
		}
		if want := int(lg.plot.W) * int(lg.plot.H) * 4; len(pix) != want {
			t.Fatalf("%v 像素长度 = %d，期望 %d", kind, len(pix), want)
		}
		if n := opaque(pix); n < 500 {
			t.Fatalf("%v 可见像素过少: %d", kind, n)
		}
		if len(c.cache.anchors) == 0 {
			t.Fatalf("%v 没有生成拾取锚点", kind)
		}
		// 锚点必须落在绘图区附近（验证投影没有跑出画面）
		for _, a := range c.cache.anchors {
			if a.x < lg.plot.X-60 || a.x > lg.plot.X+lg.plot.W+60 ||
				a.y < lg.plot.Y-60 || a.y > lg.plot.Y+lg.plot.H+60 {
				t.Fatalf("%v 锚点跑出绘图区: %.1f,%.1f plot=%+v", kind, a.x, a.y, lg.plot)
			}
		}
	}
}

// TestChart3DEmpty 空数据不应崩，也不应画出内容。
func TestChart3DEmpty(t *testing.T) {
	c := NewChart3D(Chart3DBars, nil)
	c.applyDefaults()
	lg := c.layout3D(testChart3DRect(), 1)
	pix := c.raster3D(int(lg.plot.W), int(lg.plot.H), lg)
	if pix == nil {
		t.Fatal("空数据光栅返回 nil")
	}
	if n := opaque(pix); n != 0 {
		t.Fatalf("空数据不该有像素: %d", n)
	}
}

// TestChart3DMatrix 显式矩阵模式按行优先取值。
func TestChart3DMatrix(t *testing.T) {
	c := &Chart3D{
		Kind:   Chart3DSurface,
		Rows:   2,
		Cols:   3,
		Series: []Series{{Values: []float64{1, 2, 3, 4, 5, 6}}},
	}
	if r, col := c.dims(); r != 2 || col != 3 {
		t.Fatalf("dims = %d,%d，期望 2,3", r, col)
	}
	if v := c.value(1, 2); v != 6 {
		t.Fatalf("value(1,2) = %v，期望 6", v)
	}
	if v := c.value(5, 5); v != 0 {
		t.Fatalf("越界应返回 0，得到 %v", v)
	}
}

// TestChart3DExtent 值域从 0 起算，负数保留。
func TestChart3DExtent(t *testing.T) {
	c := NewChart3D(Chart3DBars, nil, Series{Values: []float64{-5, 10}})
	lo, hi := c.extent()
	if lo != -5 || hi != 10 {
		t.Fatalf("extent = %v,%v，期望 -5,10", lo, hi)
	}
	pos := NewChart3D(Chart3DBars, nil, Series{Values: []float64{4, 8}})
	if lo, hi := pos.extent(); lo != 0 || hi != 8 {
		t.Fatalf("全正值 extent = %v,%v，期望 0,8", lo, hi)
	}
	zero := NewChart3D(Chart3DBars, nil, Series{Values: []float64{0, 0}})
	if lo, hi := zero.extent(); hi <= lo {
		t.Fatalf("全零值域应兜底成非空区间，得到 %v,%v", lo, hi)
	}
}

// TestChart3DFingerprint 指纹随数据 / 视角 / 尺寸变化，纯查询时稳定。
func TestChart3DFingerprint(t *testing.T) {
	a := testChart3D(Chart3DBars)
	b := testChart3D(Chart3DBars)
	if a.fingerprint3D(200, 150) != b.fingerprint3D(200, 150) {
		t.Fatal("同样数据 / 视角的指纹应当一致")
	}
	base := a.fingerprint3D(200, 150)
	if a.fingerprint3D(220, 150) == base {
		t.Fatal("尺寸变化应改变指纹")
	}
	a.yaw += 15
	if a.fingerprint3D(200, 150) == base {
		t.Fatal("视角变化应改变指纹")
	}
	a.yaw -= 15
	a.Series[0].Values[1] = 99
	if a.fingerprint3D(200, 150) == base {
		t.Fatal("数据变化应改变指纹")
	}
}

// TestChart3DPick 点击拾取命中最近的锚点。
func TestChart3DPick(t *testing.T) {
	c := testChart3D(Chart3DBars)
	lg := c.layout3D(testChart3DRect(), 1)
	c.raster3D(int(lg.plot.W), int(lg.plot.H), lg)
	if !c.cache.anchorsOK || len(c.cache.anchors) == 0 {
		t.Fatal("光栅后没有锚点")
	}
	a := c.cache.anchors[0]
	row, col, ok := c.pickAt(a.x, a.y)
	if !ok || row != a.row || col != a.col {
		t.Fatalf("拾取 = %d,%d,%v，期望 %d,%d", row, col, ok, a.row, a.col)
	}
	if _, _, ok := c.pickAt(-500, -500); ok {
		t.Fatal("空白处不该命中")
	}
}

// TestChart3DViewInteract 节点类型 / 默认尺寸 / 拖动旋转 / 滚轮缩放。
func TestChart3DViewInteract(t *testing.T) {
	c := testChart3D(Chart3DBars)
	c.Interactive = true
	n := Chart3DView("c3", c)
	if n.Kind != KChart3D || n.Chart3D != c {
		t.Fatalf("节点构造错误: Kind=%v", n.Kind)
	}
	y0, p0, _ := c.View()
	n.OnDrag(10, 10) // 第一次只记起点
	if y, p, _ := c.View(); y != y0 || p != p0 {
		t.Fatal("按下第一帧不该改变视角")
	}
	n.OnDrag(60, 30)
	y1, p1, _ := c.View()
	if y1 == y0 || p1 == p0 {
		t.Fatalf("拖动没改变视角: yaw %v→%v, pitch %v→%v", y0, y1, p0, p1)
	}
	n.OnDragEnd()
	_, _, z0 := c.View()
	n.OnScroll(-160)
	_, _, z1 := c.View()
	if z1 == z0 {
		t.Fatalf("滚轮没改变缩放: %v", z0)
	}
	c.SetView(-38, 26, 1)
	if y, p, z := c.View(); y != -38 || p != 26 || z != 1 {
		t.Fatalf("SetView 未生效: %v,%v,%v", y, p, z)
	}
}

// TestChart3DNoPickWithoutCallback 没设 OnPick 时点击不应崩。
func TestChart3DNoPickWithoutCallback(t *testing.T) {
	c := testChart3D(Chart3DBars)
	n := Chart3DView("c3", c)
	n.OnClickAt(50, 50)
}
