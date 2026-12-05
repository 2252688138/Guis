// guis — gallery 页面拆分：3D 图表
// 本文件属于 pages 包，与其它页面文件一起由 main.go 引入。

package pages

import (
	"fmt"
	"math"

	"github.com/2252688138/Guis/ui"
)

var (
	chart3DOnce    bool
	chart3DBars    *ui.Chart3D
	chart3DSurface *ui.Chart3D
	chart3DPicked  = "在 3D 图上拖动旋转、滚轮缩放，点击柱子回传行列"
)

// ensureChart3D 只建一次 3D 图表对象（数据与纹理缓存挂在 Chart3D 上）。
func ensureChart3D() {
	if chart3DOnce {
		return
	}
	chart3DOnce = true

	months := []string{"1月", "2月", "3月", "4月", "5月", "6月"}
	mk := func(base, amp, ph float64) []float64 {
		out := make([]float64, len(months))
		for i := range out {
			v := base + amp*math.Sin(float64(i)*0.9+ph)
			out[i] = math.Round(v*10) / 10
		}
		return out
	}
	bars := ui.NewChart3D(ui.Chart3DBars, months,
		ui.Series{Name: "华东", Values: mk(40, 12, 0.2), Color: "#4c8dff"},
		ui.Series{Name: "华南", Values: mk(30, 9, 1.6), Color: "#28c76f"},
		ui.Series{Name: "华北", Values: mk(22, 7, 3.1), Color: "#ff9f43"},
		ui.Series{Name: "西部", Values: mk(15, 6, 4.4), Color: "#ea5455"},
	)
	bars.Title = "区域月度销售（万）"
	bars.Interactive = true
	bars.OnPick = func(row, col int) {
		name := "?"
		if row >= 0 && row < len(bars.Series) {
			name = bars.Series[row].Name
		}
		v := bars.Series[row].Values[col]
		label := bars.Labels[col]
		chart3DPicked = fmt.Sprintf("%s · %s = %.1f 万", name, label, v)
		ui.RequestRedraw()
	}
	chart3DBars = bars

	// 曲面：Rows×Cols 矩阵模式，值按行优先铺满。
	const rows, cols = 9, 12
	vals := make([]float64, 0, rows*cols)
	for r := 0; r < rows; r++ {
		for col := 0; col < cols; col++ {
			v := 30 +
				18*math.Sin(float64(col)*0.55) +
				14*math.Cos(float64(r)*0.7) +
				6*math.Sin(float64(r+col)*0.4)
			vals = append(vals, math.Round(v*10)/10)
		}
	}
	surf := ui.NewChart3D(ui.Chart3DSurface, nil,
		ui.Series{Name: "热度", Values: vals, Color: "#00cfe8"})
	surf.Rows, surf.Cols = rows, cols
	surf.Title = "曲面热力图（矩阵 9×12）"
	surf.Interactive = true
	surf.Pitch = 34
	surf.Yaw = -30
	surf.OnPick = func(row, col int) {
		chart3DPicked = fmt.Sprintf("单元格 [%d,%d] = %.1f", row, col, vals[row*cols+col])
		ui.RequestRedraw()
	}
	chart3DSurface = surf
}

// chart3DCard 3D 图表卡片。
func chart3DCard(title, sub string, c *ui.Chart3D, h float32) *ui.Node {
	return ui.Card(
		ui.Title(title, sub),
		ui.Chart3DView("chart3d-"+title, c).St(ui.St().GrowTo(1).H(h)),
	).St(ui.St().GrowTo(1).FlexBasis(1).W(520).Padding(16).GapOf(10).R(14).
		BgC(ui.ColBg).Stroke(1, ui.ColStroke))
}

// chart3DRows 3D 图表展示区块（挂在「图表」页底部）。
func chart3DRows() *ui.Node {
	ensureChart3D()
	return ui.Column(
		pageHead("3D 图表组件", "柱状 / 曲面 / 散点 / 折线 · 纯 Go 软件光栅 · 透视投影 + 画家算法 + Lambert 光照 · 拖动旋转 / 滚轮缩放 / 点击拾取"),
		ui.Row(
			chart3DCard("3D 柱状图", "4 系列 × 6 列 · 顶面提亮 + 侧面明暗", chart3DBars, 320),
			chart3DCard("3D 曲面", "矩阵数据抬升 · 按高度渐变色", chart3DSurface, 320),
		).St(ui.St().GapOf(16)),
		ui.Row(
			ui.Text(chart3DPicked).St(ui.St().Text(12, 500, ui.ColTextDim).GrowTo(1)),
			ui.Btn("复位视角", ui.BtnGhost, func() {
				chart3DBars.SetView(-38, 26, 1)
				chart3DSurface.SetView(-30, 34, 1)
				chart3DPicked = "视角已复位"
				ui.RequestRedraw()
			}),
		).St(ui.St().GapOf(12)).AlignTo(ui.AlignCenter),
	).St(ui.St().GapOf(16))
}
