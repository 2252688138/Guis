// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 导航 / 状态类 CPU 组件补全：折叠面板 / 步骤条 / 提示条 / 分页 / 面包屑 /
// 弹出菜单 / 树形控件。

import (
	"strconv"

	"github.com/2252688138/Guis/ui"
)

// AlertKind 提示条类型。
type AlertKind int

const (
	// AlertInfo 信息（主强调色）。
	AlertInfo AlertKind = iota
	// AlertOK 成功。
	AlertOK
	// AlertWarn 警告。
	AlertWarn
	// AlertDanger 危险。
	AlertDanger
)

// alertStyle 返回提示条的字形与主色。
func alertStyle(k AlertKind, p Palette) (glyph, color string) {
	switch k {
	case AlertOK:
		return "✓", p.OK
	case AlertWarn:
		return "!", p.Warn
	case AlertDanger:
		return "✕", p.Danger
	}
	return "i", p.Accent
}

// Collapse 折叠面板的标题行（整个面板用卡片自绘，这里只画可点击的表头）。
// 返回本帧是否被点击（点击即由调用方切换 open）。
func (c *Ctx) Collapse(id string, r ui.RectF, title, sub string, open *bool) bool {
	p := c.Pal
	hov := c.area(id, r)
	if hov {
		c.S.FillRoundRect(r, 8, mix(p.Card, p.Ink, 0.05))
	}
	c.TextIn(ui.Rect(r.X+12, r.Y, r.W-48, r.H), title, fsBody, wtSemi, p.Ink, ui.SurfaceAlignLeft)
	glyph := "▸"
	if open != nil && *open {
		glyph = "▾"
	}
	if sub != "" {
		c.TextIn(ui.Rect(r.X+12, r.Y+r.H/2-2, r.W-48, r.H/2), sub, fsSmall, wtRegular, p.Muted, ui.SurfaceAlignLeft)
	}
	c.TextMid(ui.Rect(r.X+r.W-32, r.Y, 20, r.H), glyph, fsSmall, wtSemi, p.Muted)
	return c.hit(id)
}

// Steps 横向步骤条，cur 为当前步骤下标（0 起）。返回总高度。
func (c *Ctx) Steps(id string, r ui.RectF, items []string, cur int) float32 {
	if len(items) == 0 {
		return 0
	}
	p := c.Pal
	n := float32(len(items))
	cy := r.Y + 13
	segW := r.W / n
	for i, it := range items {
		x := r.X + segW*float32(i) + segW/2
		// 连接线
		if i < len(items)-1 {
			col := p.Border
			if i < cur {
				col = p.Accent
			}
			c.S.FillRect(ui.Rect(x+13, cy-1, segW-26, 2), col)
		}
		done := i < cur
		active := i == cur
		rad := float32(11)
		switch {
		case active:
			c.S.FillCircle(x, cy, rad, p.Accent)
			c.S.FillCircle(x, cy, rad+4, rgba(p.Accent, 0.18))
		case done:
			c.S.FillCircle(x, cy, rad, p.OK)
		default:
			c.S.FillCircle(x, cy, rad, p.Card)
			c.S.StrokeCircle(x, cy, rad, 1.5, p.Border)
		}
		label := strconv.Itoa(i + 1)
		lc := p.Muted
		if active || done {
			label, lc = "✓", "#ffffff"
		}
		c.TextMid(ui.Rect(x-10, cy-9, 20, 18), label, fsSmall, wtSemi, lc)
		tc := p.InkSub
		if active {
			tc = p.Ink
		}
		c.TextIn(ui.Rect(x-segW/2+4, cy+17, segW-8, 16), it, fsSmall, wtRegular, tc, ui.SurfaceAlignCenter)
	}
	return 46
}

// Alert 提示条（左侧色条 + 字形 + 标题 / 正文，右侧可关闭）。返回是否点了关闭。
func (c *Ctx) Alert(id string, r ui.RectF, title, text string, kind AlertKind) bool {
	p := c.Pal
	glyph, col := alertStyle(kind, p)
	c.S.FillRoundRect(r, 9, mix(p.Card, col, 0.10))
	c.S.StrokeRoundRect(r, 9, 1, mix(p.Card, col, 0.42))
	c.S.FillRoundRect(ui.Rect(r.X+1, r.Y+6, 3, r.H-12), 1.5, col)
	c.S.FillCircle(r.X+26, r.Y+r.H/2, 10, mix(col, p.Card, 0.72))
	c.TextMid(ui.Rect(r.X+16, r.Y+r.H/2-10, 20, 20), glyph, fsBody, wtSemi, col)
	tx := r.X + 44
	if title != "" {
		c.TextIn(ui.Rect(tx, r.Y+9, r.W-90, 18), title, fsBody, wtSemi, p.Ink, ui.SurfaceAlignLeft)
		if text != "" {
			c.TextIn(ui.Rect(tx, r.Y+27, r.W-90, r.H-32), text, fsSmall, wtRegular, p.InkSub, ui.SurfaceAlignLeft)
		}
	} else {
		c.TextIn(ui.Rect(tx, r.Y, r.W-90, r.H), text, fsBody, wtRegular, p.Ink, ui.SurfaceAlignLeft)
	}
	clr := ui.Rect(r.X+r.W-30, r.Y+(r.H-18)/2, 18, 18)
	hov := c.area(id+"·x", clr)
	if hov {
		c.S.FillCircle(clr.X+9, clr.Y+9, 9, mix(col, p.Card, 0.70))
	}
	c.TextMid(clr, "✕", fsSmall, wtSemi, p.Muted)
	return c.hit(id + "·x")
}

// Pagination 分页条（上一页 / 页码 / 下一页），页码超出 7 个时用省略号折叠。
// page 从 1 起。返回是否翻页。
func (c *Ctx) Pagination(id string, r ui.RectF, page *int, total int) bool {
	if page == nil || total <= 0 {
		return false
	}
	p := c.Pal
	changed := false
	if *page < 1 {
		*page = 1
	}
	if *page > total {
		*page = total
	}
	btnW, btnH := float32(30), r.H
	x := r.X
	cell := func(bid, label string, on, disabled bool, delta int) {
		br := ui.Rect(x, r.Y, btnW, btnH)
		hov := c.area(bid, br) && !disabled
		bg := p.Card
		if on {
			bg = p.Accent
		} else if hov {
			bg = mix(p.Card, p.Ink, 0.08)
		}
		c.S.FillRoundRect(br, 7, bg)
		if !on {
			c.S.StrokeRoundRect(br, 7, 1, p.Border)
		}
		col := p.InkSub
		if on {
			col = "#ffffff"
		} else if disabled {
			col = p.Border
		}
		c.TextMid(br, label, fsSmall, wtSemi, col)
		if hov && c.hit(bid) {
			np := *page + delta
			if np < 1 {
				np = 1
			}
			if np > total {
				np = total
			}
			if np != *page {
				*page = np
				changed = true
			}
		}
		x += btnW + 6
	}
	cell(id+"·prev", "‹", false, *page == 1, -1)
	// 页码窗口：最多 7 个格子，当前页居中。
	shown := total
	if shown > 7 {
		shown = 7
	}
	start := 1
	if total > 7 {
		start = *page - 3
		if start < 1 {
			start = 1
		}
		if start+shown-1 > total {
			start = total - shown + 1
		}
	}
	for i := 0; i < shown; i++ {
		pn := start + i
		pid := id + "·p" + strconv.Itoa(pn)
		br := ui.Rect(x, r.Y, btnW, btnH)
		on := pn == *page
		hov := c.area(pid, br)
		bg := p.Card
		if on {
			bg = p.Accent
		} else if hov {
			bg = mix(p.Card, p.Ink, 0.08)
		}
		c.S.FillRoundRect(br, 7, bg)
		if !on {
			c.S.StrokeRoundRect(br, 7, 1, p.Border)
		}
		col := p.InkSub
		if on {
			col = "#ffffff"
		}
		c.TextMid(br, strconv.Itoa(pn), fsSmall, wtSemi, col)
		if hov && !on && c.hit(pid) {
			*page = pn
			changed = true
		}
		x += btnW + 6
	}
	cell(id+"·next", "›", false, *page == total, 1)
	return changed
}

// Breadcrumb 面包屑（末项高亮），返回总宽度。
func (c *Ctx) Breadcrumb(r ui.RectF, items []string) float32 {
	p := c.Pal
	x := r.X
	for i, it := range items {
		col := p.Muted
		wt := wtRegular
		if i == len(items)-1 {
			col, wt = p.Ink, wtSemi
		}
		c.Text(x, r.Y+(r.H-16)/2, it, fsSmall, wt, col)
		w, _ := c.Measure(it, fsSmall, wt)
		x += w
		if i < len(items)-1 {
			c.Text(x+7, r.Y+(r.H-16)/2, "/", fsSmall, wtRegular, p.Border)
			x += 21
		}
	}
	return x - r.X
}

// Menu 弹出菜单（圆角面板 + 若干项），返回本帧被点击的项下标，无点击返回 -1。
// sep 项若为 "-" 则画成分隔线且不可点。
func (c *Ctx) Menu(id string, r ui.RectF, items []string) int {
	p := c.Pal
	c.S.Shadow(r, 10, 18, 0, 8, p.Shadow)
	c.S.FillRoundRect(r, 9, p.Panel)
	c.S.StrokeRoundRect(r, 9, 1, p.Border)
	y := r.Y + 5
	hitIdx := -1
	for i, it := range items {
		if it == "-" {
			c.S.FillRect(ui.Rect(r.X+8, y+5, r.W-16, 1), p.Border)
			y += 11
			continue
		}
		row := ui.Rect(r.X+4, y, r.W-8, 30)
		hov := c.area(id+"#"+strconv.Itoa(i), row)
		if hov {
			c.S.FillRoundRect(row, 7, mix(p.Panel, p.Accent, 0.16))
		}
		c.TextIn(ui.Rect(row.X+10, row.Y, row.W-20, row.H), it, fsBody, wtRegular, p.Ink, ui.SurfaceAlignLeft)
		if c.hit(id + "#" + strconv.Itoa(i)) {
			hitIdx = i
		}
		y += 30
	}
	return hitIdx
}

// TreeNode 树形控件节点（Children 递归）。
type TreeNode struct {
	Key      string
	Label    string
	Icon     string
	Children []TreeNode
}

// Tree 树形控件：行高固定 26，父行点箭头折叠、整行点选中。返回「选中变化」。
// open 由调用方维护（键为节点 Key，缺省视为展开）。
func (c *Ctx) Tree(id string, r ui.RectF, nodes []TreeNode, sel *string, open map[string]bool) bool {
	changed := false
	rowH := float32(26)
	var walk func(list []TreeNode, depth int, y *float32)
	walk = func(list []TreeNode, depth int, y *float32) {
		for _, n := range list {
			if *y > r.Y+r.H {
				return
			}
			row := ui.Rect(r.X, *y, r.W, rowH)
			x := row.X + 8 + float32(depth)*16
			expanded := open == nil || open[n.Key] || !mapHas(open, n.Key)
			if len(n.Children) > 0 {
				ar := ui.Rect(x, row.Y, 16, rowH)
				hov := c.area(id+"·ar·"+n.Key, ar)
				col := c.Pal.Muted
				if hov {
					col = c.Pal.Ink
				}
				glyph := "▸"
				if expanded {
					glyph = "▾"
				}
				c.TextMid(ar, glyph, fsSmall, wtSemi, col)
				if c.hit(id + "·ar·" + n.Key) {
					if open != nil {
						open[n.Key] = !expanded
					}
				}
			}
			body := ui.Rect(row.X+4, row.Y, row.W-8, rowH)
			hov := c.area(id+"·"+n.Key, body)
			selected := sel != nil && *sel == n.Key
			if selected {
				c.S.FillRoundRect(body, 6, rgba(c.Pal.Accent, 0.16))
			} else if hov {
				c.S.FillRoundRect(body, 6, mix(c.Pal.Card, c.Pal.Ink, 0.05))
			}
			label := n.Label
			lx := x + 18
			if n.Icon != "" {
				c.Text(lx, row.Y+4, n.Icon, fsSmall, wtRegular, c.Pal.Muted)
				lx += 18
			}
			col := c.Pal.InkSub
			if selected {
				col = c.Pal.Ink
			}
			c.TextIn(ui.Rect(lx, row.Y, row.X+row.W-lx-8, rowH), label, fsSmall, wtRegular, col, ui.SurfaceAlignLeft)
			if c.hit(id+"·"+n.Key) && sel != nil && *sel != n.Key {
				*sel = n.Key
				changed = true
			}
			*y += rowH
			if expanded && len(n.Children) > 0 {
				walk(n.Children, depth+1, y)
			}
		}
	}
	y := r.Y
	walk(nodes, 0, &y)
	return changed
}

// mapHas 判断 map 是否显式设置了键（缺省值语义：未设置视为展开）。
func mapHas(m map[string]bool, k string) bool {
	if m == nil {
		return false
	}
	_, ok := m[k]
	return ok
}
