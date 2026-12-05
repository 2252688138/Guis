// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

// Surface 的文字排版：测量、折行、省略号、描边。
//
//	w, h := st.MeasureText("一段可能很长的标题", ui.SurfaceTextStyle{MaxW: 200, Ellipsis: true})
//	st.Text(8, 8, "标题", ui.SurfaceTextStyle{Stroke: "#000", StrokeW: 1.5})

import (
	"github.com/2252688138/Guis/internal/text"
)

// surfaceTextRow 一行排版结果（设备像素宽度）。
type surfaceTextRow struct {
	rs []rune
	w  float32
}

// surfaceAdvance 单个字符的步进宽度。
func surfaceAdvance(f *text.Font, r rune) float32 {
	if f == nil {
		return 0
	}
	if g := f.GlyphFor(r); g != nil {
		return g.Advance
	}
	return 0
}

// surfaceLayoutText 排版：\n 换行 + maxW 折行；ellipsis 为真时超宽行截断并加省略号。
func surfaceLayoutText(str string, f *text.Font, maxW float32, ellipsis bool) []surfaceTextRow {
	if f == nil || str == "" {
		return nil
	}
	rows := make([]surfaceTextRow, 0, 4)
	line := make([]rune, 0, 32)
	var pen float32
	dotsW := surfaceAdvance(f, '…')
	flush := func() {
		rs := append([]rune(nil), line...)
		w := pen
		if ellipsis && maxW > 0 && w+dotsW > maxW && len(rs) > 0 {
			for len(rs) > 1 && w+dotsW > maxW {
				w -= surfaceAdvance(f, rs[len(rs)-1])
				rs = rs[:len(rs)-1]
			}
			if w+dotsW <= maxW {
				rs = append(rs, '…')
				w += dotsW
			}
		}
		rows = append(rows, surfaceTextRow{rs: rs, w: w})
		line = line[:0]
		pen = 0
	}
	for _, r := range str {
		if r == '\n' {
			flush()
			continue
		}
		adv := surfaceAdvance(f, r)
		if maxW > 0 && pen+adv > maxW && pen > 0 && !ellipsis {
			flush()
		}
		line = append(line, r)
		pen += adv
	}
	flush()
	return rows
}

// surfaceLineHeight 实际行高（设备像素）。
func surfaceLineHeight(f *text.Font, lineH float32) float32 {
	if f == nil {
		return lineH
	}
	sc := f.Scale()
	if sc <= 0 {
		sc = 1
	}
	if lineH > 0 {
		return lineH
	}
	if f.LineHeight > 0 {
		return f.LineHeight * sc
	}
	return f.Size * sc * 1.4
}

// MeasureText 测量文字占用的逻辑像素尺寸（与 Text 的排版规则完全一致）。
// 返回宽度为最长一行，高度为行数 × 行高。
func (s *Surface) MeasureText(str string, st SurfaceTextStyle) (w, h float32) {
	s.ensure()
	if str == "" {
		return 0, 0
	}
	f := st.Font
	if f == nil {
		f = s.font
	}
	if f == nil {
		return 0, 0
	}
	rows := surfaceLayoutText(str, f, s.dw(st.MaxW), st.Ellipsis)
	if len(rows) == 0 {
		return 0, 0
	}
	maxRow := float32(0)
	for _, r := range rows {
		maxRow = maxf(maxRow, r.w)
	}
	lh := surfaceLineHeight(f, s.dw(st.LineH))
	inv := float32(1)
	if s.scale > 0 {
		inv = 1 / s.scale
	}
	return maxRow * inv, float32(len(rows)) * lh * inv
}

// surfaceStrokeOffsets 文字描边的 8 个方向偏移（单位：描边宽度）。
var surfaceStrokeOffsets = [8][2]float32{
	{-1, 0}, {1, 0}, {0, -1}, {0, 1},
	{-1, -1}, {1, -1}, {-1, 1}, {1, 1},
}
