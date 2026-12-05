// guis — galleryCPU：办公文档页（对标 cmd/gallery 的 office）
// Excel 表格 / Word 文档 / PDF 预览，全部 CPU 绘制。

package main

import (
	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 办公页状态。
var (
	oTab   int
	oPage  int     = 1
	oZoom  float32 = 1
	oCell  int
	oSheet = [][]string{
		{"部门", "Q1", "Q2", "Q3", "Q4", "合计"},
		{"研发", "128", "146", "162", "184", "620"},
		{"设计", "64", "72", "68", "80", "284"},
		{"运营", "42", "51", "58", "62", "213"},
		{"市场", "38", "44", "49", "55", "186"},
		{"合计", "272", "313", "337", "381", "1303"},
	}
)

// pageOffice 第 10 页：办公文档。
func (a *app) pageOffice(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("办公文档", "Excel / Word / PDF 读写与渲染 · 打印预览 —— CPU 直接排版到 Surface")

	row := g.row(40)
	cx.Tabs("o.tabs", ui.Rect(row.X, row.Y, 320, 34), []string{"Excel", "Word", "PDF"}, &oTab)
	cx.TextIn(ui.Rect(row.X+340, row.Y+8, 60, 18), "缩放", 11, 400, p.muted, ui.SurfaceAlignLeft)
	cx.Slider("o.zoom", ui.Rect(row.X+390, row.Y+6, 160, 22), &oZoom, 0.6, 1.4)

	switch oTab {
	case 0:
		// ---- Excel 表格 ----
		row = g.row(300)
		in := cx.Card(row, "销售汇总.xlsx", "合并单元格 + 表头底色 + 数字右对齐 + 点击选中单元格")
		nRows, nCols := len(oSheet), len(oSheet[0])
		cw := in.W / float32(nCols)
		rh := float32(30) * minF(oZoom, 1.15)
		for ri := 0; ri < nRows; ri++ {
			y := in.Y + float32(ri)*rh
			for ci := 0; ci < nCols; ci++ {
				r := ui.Rect(in.X+float32(ci)*cw, y, cw, rh)
				cellID := ri*nCols + ci
				bg := p.card
				if ri == 0 {
					bg = fx(p.accent, 0.16)
				} else if ri%2 == 0 {
					bg = fx(p.bg, 0.45)
				}
				if cellID == oCell {
					bg = fx(p.accent, 0.28)
				}
				cx.S.FillRect(r, bg)
				cx.S.StrokeRect(r, 1, fx(p.border, 0.8))
				align := ui.SurfaceAlignLeft
				if ri > 0 && ci > 0 {
					align = ui.SurfaceAlignRight
				}
				wt := int32(400)
				if ri == 0 || ri == nRows-1 {
					wt = 600
				}
				cx.TextIn(ui.Rect(r.X+8, r.Y, r.W-12, rh), oSheet[ri][ci], 11, wt, p.ink, align)
				if mx, my, ok := a.mouse(); ok && insideRect(r, mx, my) && a.clickT > 0.05 {
					oCell = cellID
				}
			}
		}
		cx.TextIn(ui.Rect(in.X, in.Y+float32(nRows)*rh+10, in.W, 18), "共 5 行 6 列 · 选中单元格 "+fmtInt(oCell)+" · 支持导出 PDF", 11, 400, p.muted, ui.SurfaceAlignLeft)

	case 1:
		// ---- Word 文档 ----
		cols := g.cols(2, 330)
		in := cx.Card(cols[0], "季度总结.docx", "A4 纸张比例 + 段落排版 + 打印预览")
		paper := ui.Rect(in.X, in.Y, minF(in.W*0.72, 300), 300)
		cx.S.Shadow(paper, 4, 12, 0, 4, "rgba(0,0,0,0.3)")
		cx.S.FillRect(paper, "#ffffff")
		a.txt(paper.X+20, paper.Y+18, "季度工作总结", 14, 700, "#111827")
		a.surf.FillRect(ui.Rect(paper.X+20, paper.Y+40, paper.W-40, 1), "#e5e7eb")
		y := paper.Y + 52
		paras := []string{
			"本季度完成 14 个 CPU 绘制页面的迁移，覆盖按钮、表单、",
			"列表、图表、终端等全部组件分类。",
			"性能方面，静止帧不再产生重绘，交互帧上限 30fps。",
			"下一季度将补齐视频与 PDF 的真实解码预览。",
		}
		for _, pa := range paras {
			y += a.richLine(p, paper.X+20, y, pa, paper.W-40, 10, 16)
		}
		cx.TextIn(ui.Rect(in.X, in.Y+308, in.W, 18), "页码 1 / 3 · 导出 PDF 可直接打印", 10.5, 400, p.muted, ui.SurfaceAlignLeft)

		in = cx.Card(cols[1], "文档信息", "字数 / 页数 / 打印设置")
		cx.KV(ui.Rect(in.X, in.Y, in.W, 120), [][2]string{
			{"页数", "3"},
			{"字数", "1,286"},
			{"纸张", "A4 210×297mm"},
			{"边距", "上下 25mm"},
		})
		if cx.Button("o.print", ui.Rect(in.X, in.Y+140, 108, 32), "打印预览", softui.Primary) {
			a.toast, a.toastT = "打印预览（CPU 排版）", 1.4
		}
		if cx.Button("o.pdf", ui.Rect(in.X+118, in.Y+140, 108, 32), "导出 PDF", softui.Secondary) {
			a.toast, a.toastT = "已导出 季度总结.pdf", 1.4
		}

	case 2:
		// ---- PDF 预览 ----
		row = g.row(330)
		in := cx.Card(row, "surface-guide.pdf", "逐页缩略图 + 页码导航 + 缩放")
		pw := 150 * oZoom
		ph := pw * 1.414
		for i := 0; i < 4; i++ {
			r := ui.Rect(in.X+float32(i)*(pw+16), in.Y, pw, minF(ph, 250))
			page := i + 1
			cx.S.Shadow(r, 3, 10, 0, 3, "rgba(0,0,0,0.3)")
			cx.S.FillRect(r, map[bool]string{true: "#ffffff", false: "#f1f5f9"}[page == oPage])
			if page == oPage {
				cx.S.StrokeRect(ui.Rect(r.X-1, r.Y-1, r.W+2, r.H+2), 2, p.accent)
			}
			// 假装排版：标题条 + 若干行
			a.surf.FillRect(ui.Rect(r.X+10, r.Y+12, r.W*0.5, 6), "#111827")
			for li := 0; li < 8; li++ {
				a.surf.FillRect(ui.Rect(r.X+10, r.Y+26+float32(li)*9, (r.W-20)*(0.9-0.06*float32(li%4)), 3), "#cbd5e1")
			}
			cx.TextIn(ui.Rect(r.X, r.Y+r.H-18, r.W, 14), fmtInt(page), 9.5, 400, "#64748b", ui.SurfaceAlignCenter)
			if mx, my, ok := a.mouse(); ok && insideRect(r, mx, my) && a.clickT > 0.05 {
				oPage = page
			}
		}
		cx.Pagination("o.page", ui.Rect(in.X, in.Y+262, 300, 30), &oPage, 8)
	}

	g.end()
}
