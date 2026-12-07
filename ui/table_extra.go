// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"fmt"
	"math"
	"strconv"
)

// 表格增强：虚拟滚动、分组折叠、合计行、列宽拖拽。
//
//	ui.TableV(ui.TableVConfig{
//	    Key:     "Users",
//	    Headers: []string{"姓名", "角色", "最近活跃"},
//	    Widths:  []float32{200, 120, 0},   // 0 = 弹性列
//	    RowH:    40, Height: 460,
//	    Count:   len(users),
//	    Row:     func(i int) []*ui.Node { return []*ui.Node{...} },
//	    OnRow:   func(i int) { open(users[i]) },
//	})

// TableGroup 分组区间（Start 起 Count 行）。
type TableGroup struct {
	Label string
	Start int
	Count int
}

var (
	tableWidths  = map[string][]float32{}
	tableCollaps = map[string]map[int]bool{}
	tableDragCol = map[string]int{}
	tableDragW   = map[string]float32{}
	tableDragX   = map[string]float32{}
)

// TableColWidth 读取某列当前宽度（拖拽后）。
func TableColWidth(key string, col int) float32 {
	if ws, ok := tableWidths[key]; ok && col >= 0 && col < len(ws) {
		return ws[col]
	}
	return 0
}

// SetTableColWidth 设置某列宽度（并持久化）。
func SetTableColWidth(key string, col int, w float32) {
	ws := tableWidths[key]
	if col < 0 || col >= len(ws) {
		return
	}
	ws[col] = w
	SetPrefFloat(fmt.Sprintf("table.%s.w%d", key, col), w)
	RequestRedraw()
}

// ---- 通用拖拽重排 ----

// ReorderListOptions 拖拽重排列表参数。
type ReorderListOptions struct {
	Key      string
	Count    int
	RowH     float32
	Height   float32
	Row      func(i int) *Node
	OnMove   func(from, to int)
	Disabled bool
}

var (
	reorderDrag   = map[string]int{}  // 正在拖动的源行
	reorderTarget = map[string]int{}  // 拖动过程中的目标行
	reorderStale  = map[string]bool{} // 松手后待清理（防拖动行滚出可视区后状态残留）
)

// reorderTargetAt 由鼠标位置算出目标行（布局或鼠标状态缺失时返回 false）。
func reorderTargetAt(key string, count int, rowH float32) (int, bool) {
	if key == "" || count <= 0 || rowH <= 0 {
		return 0, false
	}
	r, ok := LastFrameOf(key)
	if !ok {
		return 0, false
	}
	_, my := MousePos()
	// rel 相对滚动内容顶部：容器 Y 不含滚动偏移，指针位置要补上。
	rel := my - r.Y + ScrollOffset(key)
	t := int(rel / rowH)
	if t < 0 {
		t = 0
	}
	if t >= count {
		t = count - 1
	}
	return t, true
}

// ReorderList 固定行高、整行拖动重排的列表（插入位置高亮 + 松手回调）。
func ReorderList(opts ReorderListOptions) *Node {
	if opts.Key == "" {
		opts.Key = "reorder"
	}
	if opts.RowH <= 0 {
		opts.RowH = 40
	}
	if opts.Height <= 0 {
		opts.Height = 360
	}
	from, dragging := reorderDrag[opts.Key]
	if dragging && !MouseDown() {
		// 松手帧 App 先渲染再分发 OnDragEnd，故延迟一帧清理；
		// 若拖动行已滚出可视区导致 OnDragEnd 丢失，这里兜底清掉残留拖动态。
		if reorderStale[opts.Key] {
			delete(reorderDrag, opts.Key)
			delete(reorderTarget, opts.Key)
			delete(reorderStale, opts.Key)
			dragging = false
			from = -1
		} else {
			reorderStale[opts.Key] = true
			RequestRedraw()
		}
	} else if dragging {
		delete(reorderStale, opts.Key)
	}
	if !dragging {
		from = -1
	}
	to, hasTo := reorderTarget[opts.Key]
	if dragging && !hasTo {
		to = from
	}
	off := ScrollOffset(opts.Key)
	first, last := VListVisible(opts.Count, off, opts.Height, opts.RowH, 3)
	items := make([]*Node, 0, last-first+2)
	if first > 0 {
		items = append(items, Box().St(St().H(float32(first)*opts.RowH)))
	}
	for i := first; i < last; i++ {
		idx := i
		key := opts.Key
		row := opts.Row(i)
		if row == nil {
			row = Box().St(St().H(opts.RowH))
		}
		if from == idx {
			row.St(St().Fade(0.45))
		}
		row.K(fmt.Sprintf("%s-item-%d", key, idx))
		if !opts.Disabled && opts.OnMove != nil {
			row.OnPress = func() {
				reorderDrag[key] = idx
				reorderTarget[key] = idx
				RequestRedraw()
			}
			// OnDrag 必须注册：App 只有在 OnDrag != nil 时才建立 dragKey，
			// 否则松手时的 OnDragEnd 永远不会分发（现象就是拖拽完全没反应）。
			row.OnDrag = func(_, _ float32) {
				if t, ok := reorderTargetAt(key, opts.Count, opts.RowH); ok {
					reorderTarget[key] = t
				}
				RequestRedraw()
			}
			row.OnDragEnd = func() {
				start, ok := reorderDrag[key]
				target, tok := reorderTarget[key]
				delete(reorderDrag, key)
				delete(reorderTarget, key)
				if !ok {
					RequestRedraw()
					return
				}
				if !tok {
					target = start
				}
				if target != start {
					opts.OnMove(start, target)
				}
				RequestRedraw()
			}
		}
		items = append(items, row)
	}
	if rest := opts.Count - last; rest > 0 {
		items = append(items, Box().St(St().H(float32(rest)*opts.RowH)))
	}
	layers := append([]*Node{}, items...)
	// 插入位置指示线：仅在拖动中按目标行绘制（滚动后仍跟随内容坐标系）。
	if dragging && to >= first && to < last {
		layers = append(layers, Box().St(St().Wp(100).H(2).BgC(ColPrimary).
			AbsTL(0, float32(to-first)*opts.RowH).NoFocusRing()))
	}
	return Scroll(layers...).K(opts.Key).St(St().H(opts.Height))
}

// MoveSlice 就地移动元素（from → to），供 OnMove 回调使用。
func MoveSlice[T any](items []T, from, to int) []T {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
		return items
	}
	v := items[from]
	if from < to {
		copy(items[from:to], items[from+1:to+1])
	} else {
		copy(items[to+1:from+1], items[to:from])
	}
	items[to] = v
	return items
}

// ---- 兼容小工具 ----

// parseFloatDefault 解析浮点，失败返回 def。
func parseFloatDefault(s string, def float32) float32 {
	if v, err := strconv.ParseFloat(s, 32); err == nil {
		return float32(v)
	}
	return def
}

// roundTo 四舍五入到指定小数位。
func roundTo(v float32, dec int) float32 {
	p := math.Pow(10, float64(dec))
	return float32(math.Round(float64(v)*p) / p)
}
