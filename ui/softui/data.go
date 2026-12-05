// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 数据类控件：表格 / 页签 / 列表 / 侧栏导航 / 统计卡 / 键值表。
// 命中与绘制同样是一次遍历完成，交互结果通过返回值或指针写回。

import "github.com/2252688138/Guis/ui"

// scrollOf 处理滚轮滚动并返回累积偏移（内容高度超出视口时才生效）。
func (c *Ctx) scrollOf(id string, view ui.RectF, contentH, viewH float32) float32 {
	maxOff := contentH - viewH
	if maxOff <= 0 {
		delete(c.scroll, id)
		return 0
	}
	off := c.scroll[id]
	if c.inside && insideRect(view, c.mx, c.my) && c.wheel != 0 {
		off -= c.wheel * 30
		c.scroll[id] = off
	}
	return clampF(off, 0, maxOff)
}

// Column 表格列定义。
type Column struct {
	// Title 表头文字。
	Title string
	// Width 列宽（0 = 参与均分剩余宽度）。
	Width float32
	// Align 单元格对齐（ui.SurfaceAlignLeft / Center / Right）。
	Align int
}

// TableRowH 表格行高（逻辑像素）。
const TableRowH float32 = 30

// TableHeadH 表头行高。
const TableHeadH float32 = 32

// Table 表格：表头 + 斑马纹行 + hover / 选中高亮，返回本帧点击的行号（-1 = 无）。
// 行数超过可视高度的部分被裁剪（需要滚动时由调用方先做偏移）。
func (c *Ctx) Table(id string, r ui.RectF, cols []Column, rows [][]string, sel *int) int {
	p := c.Pal
	if len(cols) == 0 || r.W <= 0 || r.H <= 0 {
		return -1
	}
	// 列宽：固定宽先分配，0 宽列均分剩余。
	fixed := float32(0)
	auto := 0
	for _, col := range cols {
		if col.Width > 0 {
			fixed += col.Width
		} else {
			auto++
		}
	}
	autoW := float32(0)
	if auto > 0 {
		autoW = (r.W - fixed) / float32(auto)
		if autoW < 40 {
			autoW = 40
		}
	}
	xs := make([]float32, len(cols))
	ws := make([]float32, len(cols))
	x := r.X
	for i, col := range cols {
		w := col.Width
		if w <= 0 {
			w = autoW
		}
		xs[i], ws[i] = x, w
		x += w
	}

	// 表头
	head := ui.Rect(r.X, r.Y, r.W, TableHeadH)
	c.S.FillRoundRect(head, 8, p.Card)
	for i, col := range cols {
		cr := ui.Rect(xs[i]+12, head.Y, ws[i]-24, head.H)
		if cr.W <= 0 {
			continue
		}
		c.TextIn(cr, col.Title, fsSmall, wtSemi, p.Muted, col.Align)
	}

	clicked := -1
	body := ui.Rect(r.X, r.Y+TableHeadH, r.W, r.H-TableHeadH)
	off := c.scrollOf(id, body, float32(len(rows))*TableRowH+6, body.H)
	c.S.Clip(body, func() {
		y := body.Y + 6 - off
		for ri, row := range rows {
			if y > r.Y+r.H {
				break
			}
			rr := ui.Rect(r.X, y, r.W, TableRowH)
			c.area(id+"/"+itoa(ri), rr)
			hov := c.hotID == id+"/"+itoa(ri)
			isSel := sel != nil && *sel == ri
			switch {
			case isSel:
				c.S.FillRoundRect(rr, 6, p.Selection)
			case hov:
				c.S.FillRoundRect(rr, 6, p.Fade(p.Ink, 0.05))
			case ri%2 == 1:
				c.S.FillRoundRect(rr, 6, p.Fade(p.Ink, 0.025))
			}
			for i := range cols {
				if i >= len(row) {
					break
				}
				cr := ui.Rect(xs[i]+12, rr.Y, ws[i]-24, rr.H)
				if cr.W <= 0 {
					continue
				}
				ink := p.InkSub
				if isSel {
					ink = p.Ink
				}
				c.TextIn(cr, row[i], fsBody, wtRegular, ink, cols[i].Align)
			}
			if c.hit(id + "/" + itoa(ri)) {
				clicked = ri
				if sel != nil {
					*sel = ri
				}
			}
			y += TableRowH
		}
		if len(rows) == 0 {
			c.TextIn(ui.Rect(r.X, r.Y+TableHeadH+16, r.W, TableRowH), "暂无数据", fsBody, wtRegular, p.Muted, ui.SurfaceAlignCenter)
		}
	})
	return clicked
}

// Tabs 下划线式页签，返回本帧选中项是否变化。
func (c *Ctx) Tabs(id string, r ui.RectF, items []string, cur *int) bool {
	p := c.Pal
	changed := false
	x := r.X
	indicatorX, indicatorW := float32(-1), float32(0)
	for i, it := range items {
		tw, _ := c.Measure(it, fsBody, wtMedium)
		w := tw + 28
		tr := ui.Rect(x, r.Y, w, r.H)
		hov := c.area(id+"/"+itoa(i), tr)
		on := cur != nil && *cur == i
		if c.hit(id+"/"+itoa(i)) && cur != nil && *cur != i {
			*cur = i
			changed = true
			on = true
		}
		ink := p.InkSub
		switch {
		case on:
			ink = p.Ink
		case hov:
			ink = mix(p.InkSub, p.Ink, 0.6)
		}
		c.TextMid(tr, it, fsBody, wtMedium, ink)
		if on {
			indicatorX, indicatorW = x+w*0.25, w*0.5
		}
		x += w
	}
	c.S.FillRect(ui.Rect(r.X, r.Y+r.H-1, r.W, 1), p.Border)
	if indicatorX >= 0 {
		c.S.FillRoundRect(ui.Rect(indicatorX, r.Y+r.H-2.5, indicatorW, 2.5), 1.25, p.Accent)
	}
	return changed
}

// List 行列表（可选中），返回本帧选中项是否变化。
func (c *Ctx) List(id string, r ui.RectF, items []string, sel *int) bool {
	const rowH float32 = 32
	p := c.Pal
	changed := false
	off := c.scrollOf(id, r, float32(len(items))*32, r.H)
	c.S.Clip(r, func() {
		y := r.Y - off
		for i, it := range items {
			if y > r.Y+r.H {
				break
			}
			rr := ui.Rect(r.X, y, r.W, rowH)
			hov := c.area(id+"/"+itoa(i), rr)
			isSel := sel != nil && *sel == i
			if c.hit(id+"/"+itoa(i)) && sel != nil && *sel != i {
				*sel = i
				changed = true
				isSel = true
			}
			switch {
			case isSel:
				c.S.FillRoundRect(rr, 6, p.Selection)
			case hov:
				c.S.FillRoundRect(rr, 6, p.Fade(p.Ink, 0.05))
			}
			ink := p.InkSub
			if isSel {
				ink = p.Ink
			}
			c.TextIn(ui.Rect(rr.X+12, rr.Y, rr.W-24, rr.H), it, fsBody, wtRegular, ink, ui.SurfaceAlignLeft)
			y += rowH
		}
	})
	return changed
}

// NavItem 侧栏导航项。
type NavItem struct {
	// Glyph 图标字符（可空）。
	Glyph string
	// Label 主标题。
	Label string
	// Desc 副标题（可空）。
	Desc string
}

// NavList 侧栏导航，返回本帧选中项是否变化。
func (c *Ctx) NavList(id string, r ui.RectF, items []NavItem, cur *int) bool {
	const rowH float32 = 44
	p := c.Pal
	changed := false
	off := c.scrollOf(id, r, float32(len(items))*32, r.H)
	c.S.Clip(r, func() {
		y := r.Y - off
		for i, it := range items {
			if y > r.Y+r.H {
				break
			}
			rr := ui.Rect(r.X, y, r.W, rowH)
			hov := c.area(id+"/"+itoa(i), rr)
			isSel := cur != nil && *cur == i
			if c.hit(id+"/"+itoa(i)) && cur != nil && *cur != i {
				*cur = i
				changed = true
				isSel = true
			}
			switch {
			case isSel:
				c.S.FillRoundRect(rr, 8, p.Selection)
				c.S.FillRoundRect(ui.Rect(rr.X, rr.Y+8, 3, rr.H-16), 1.5, p.Accent)
			case hov:
				c.S.FillRoundRect(rr, 8, p.Fade(p.Ink, 0.05))
			}
			tx := rr.X + 12
			if it.Glyph != "" {
				gr := ui.Rect(rr.X+8, rr.Y, 24, rr.H)
				ink := p.Muted
				if isSel {
					ink = p.Accent
				}
				c.TextMid(gr, it.Glyph, fsBody, wtRegular, ink)
				tx = rr.X + 38
			}
			ink := p.InkSub
			if isSel {
				ink = p.Ink
			}
			titleR := ui.Rect(tx, rr.Y, rr.W-(tx-rr.X)-10, rowH)
			if it.Desc == "" {
				c.TextIn(titleR, it.Label, fsBody, wtMedium, ink, ui.SurfaceAlignLeft)
			} else {
				c.TextIn(ui.Rect(tx, rr.Y+5, titleR.W, rowH/2-3), it.Label, fsBody, wtMedium, ink, ui.SurfaceAlignLeft)
				c.TextIn(ui.Rect(tx, rr.Y+rowH/2-2, titleR.W, rowH/2-4), it.Desc, fsSmall, wtRegular, p.Muted, ui.SurfaceAlignLeft)
			}
			y += rowH
		}
	})
	return changed
}

// Stat 统计卡：标签 + 大号数值 + 涨跌（up 决定颜色）。
func (c *Ctx) Stat(r ui.RectF, label, value, delta string, up bool) {
	p := c.Pal
	c.S.FillRoundRect(r, 10, p.Card)
	c.S.StrokeRoundRect(r, 10, 1, p.Border)
	c.TextIn(ui.Rect(r.X+12, r.Y+8, r.W-24, 16), label, fsSmall, wtRegular, p.Muted, ui.SurfaceAlignLeft)
	c.TextIn(ui.Rect(r.X+12, r.Y+26, r.W-24, 28), value, 22, wtSemi, p.Ink, ui.SurfaceAlignLeft)
	if delta != "" {
		col := p.OK
		if !up {
			col = p.Danger
		}
		// 直接定位绘制：TextIn 会按 MaxW 截断，宽度不足时涨跌值会变成「+8.2…」。
		dw, _ := c.Measure(delta, fsSmall, wtMedium)
		c.Text(r.X+r.W-12-dw, r.Y+8, delta, fsSmall, wtMedium, col)
	}
}

// KV 键值表（详情面板 / 属性列表），返回占用高度。
func (c *Ctx) KV(r ui.RectF, rows [][2]string) float32 {
	const rowH float32 = 26
	p := c.Pal
	keyW := r.W * 0.42
	for i, kv := range rows {
		y := r.Y + float32(i)*rowH
		if y+rowH > r.Y+r.H {
			break
		}
		if i%2 == 1 {
			c.S.FillRoundRect(ui.Rect(r.X, y, r.W, rowH), 5, p.Fade(p.Ink, 0.025))
		}
		c.TextIn(ui.Rect(r.X+8, y, keyW-8, rowH), kv[0], fsBody, wtRegular, p.Muted, ui.SurfaceAlignLeft)
		c.TextIn(ui.Rect(r.X+keyW, y, r.W-keyW-8, rowH), kv[1], fsBody, wtMedium, p.Ink, ui.SurfaceAlignLeft)
	}
	return float32(len(rows)) * rowH
}
