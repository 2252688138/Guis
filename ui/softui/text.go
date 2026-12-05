// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 文本绘制辅助：组件里所有文字都走这里，字号 / 字重按需取字体并缓存。
// Surface 一个画布只有一种默认字体，标题与正文混排时必须显式给 Font。

import (
	"github.com/2252688138/Guis/internal/text"
	"github.com/2252688138/Guis/ui"
)

// font 取（并缓存）指定字号 / 字重的字体。
func (c *Ctx) font(size float32, weight int32) *text.Font {
	if size <= 0 {
		size = 13
	}
	k := fontKey{size: int32(size*4 + 0.5), weight: weight}
	if f, ok := c.fonts[k]; ok {
		return f
	}
	f := text.NewFont("", size, weight, c.Scale)
	c.fonts[k] = f
	return f
}

// Measure 测量单行文本尺寸（逻辑像素）。
func (c *Ctx) Measure(str string, size float32, weight int32) (w, h float32) {
	return c.S.MeasureText(str, ui.SurfaceTextStyle{Font: c.font(size, weight)})
}

// Text 左对齐文本（x 左边界、y 顶部）。
func (c *Ctx) Text(x, y float32, str string, size float32, weight int32, color string) {
	c.S.Text(x, y, str, ui.SurfaceTextStyle{Font: c.font(size, weight), Color: color})
}

// TextMid 在矩形内水平垂直居中（单行）。
func (c *Ctx) TextMid(r ui.RectF, str string, size float32, weight int32, color string) {
	st := ui.SurfaceTextStyle{Font: c.font(size, weight), Color: color}
	w, h := c.S.MeasureText(str, st)
	c.S.Text(r.X+(r.W-w)/2, r.Y+(r.H-h)/2, str, st)
}

// TextRight 在矩形内右对齐并垂直居中，返回文字宽度。
func (c *Ctx) TextRight(r ui.RectF, str string, size float32, weight int32, color string) float32 {
	st := ui.SurfaceTextStyle{Font: c.font(size, weight), Color: color}
	w, h := c.S.MeasureText(str, st)
	c.S.Text(r.X+r.W-w, r.Y+(r.H-h)/2, str, st)
	return w
}

// TextIn 在矩形内按 align 对齐（ui.SurfaceAlignLeft / Center / Right），
// 超宽单行截断加省略号，垂直居中。
func (c *Ctx) TextIn(r ui.RectF, str string, size float32, weight int32, color string, align int) {
	f := c.font(size, weight)
	st := ui.SurfaceTextStyle{
		Font: f, Color: color, MaxW: r.W, Align: align, Ellipsis: true,
	}
	_, h := c.S.MeasureText(str, ui.SurfaceTextStyle{Font: f})
	c.S.Text(r.X, r.Y+(r.H-h)/2, str, st)
}

// TextWrap 段落折行（MaxW 按 r.W），返回占用高度；行高超出的部分由调用方裁剪。
func (c *Ctx) TextWrap(r ui.RectF, str string, size float32, weight int32, lineH float32, color string) float32 {
	st := ui.SurfaceTextStyle{Font: c.font(size, weight), Color: color, MaxW: r.W, LineH: lineH}
	_, h := c.S.MeasureText(str, st)
	c.S.Text(r.X, r.Y, str, st)
	return h
}
