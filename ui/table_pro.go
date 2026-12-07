// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"fmt"
)

// 表格增强版 TableV：在「虚拟滚动 + 分组折叠 + 合计行 + 列宽拖拽 + 排序」之上
// 追加多选、行状态着色、列筛选、列显隐、冻结列横向翻列、单元格编辑、
// 加载骨架、导出数据登记。
//
//	ui.TableV(ui.TableVConfig{
//	    Key:     "Users",
//	    Headers: []string{"姓名", "角色", "最近活跃"},
//	    Widths:  []float32{200, 120, 0},   // 0 = 弹性列
//	    RowH:    40, Height: 460,
//	    Count:   len(users),
//	    Row:     func(i int) []*ui.Node { return []*ui.Node{...} },
//	    Checkable: true, OnCheck: func(i int, on bool) { ... },
//	    RowState:  func(i int) ui.RowState { ... },
//	    Filters:   [][]string{nil, {"管理员", "访客"}},
//	    ColMenu:   true,
//	    FreezeCols: 1,
//	    Editable:  true,
//	    CellValue: func(i, col int) string { ... },
//	    OnEdit:    func(i, col int, v string) { ... },
//	    Loading:   loading, EmptyText: "还没有用户",
//	    Export: func() ([]string, [][]string) { ... },
//	})

// RowState 行状态：整行底色 + 左侧状态条（RowDisabled 额外降低不透明度）。
type RowState int

const (
	// RowNormal 常规行。
	RowNormal RowState = iota
	// RowOk 成功行（绿色）。
	RowOk
	// RowWarn 警告行（橙色）。
	RowWarn
	// RowDanger 危险行（红色）。
	RowDanger
	// RowDisabled 禁用行（灰化）。
	RowDisabled
)

// TableSelectStyle 选中行样式。
type TableSelectStyle int

const (
	// TableSelectTint 淡主色底 + 左侧主色条（默认）。
	TableSelectTint TableSelectStyle = iota
	// TableSelectBar 只画左侧主色条，保留斑马纹 / 行状态底色。
	TableSelectBar
)

// tableAlpha 主题色 + 透明度：不写死 rgba，切主题后自动跟随。
func tableAlpha(base string, a float32) any {
	p := C(base)
	p.A *= a
	return p
}

// tableStateColor 行状态强调色（左侧条）。
func tableStateColor(state RowState) string {
	switch state {
	case RowOk:
		return ColSuccess
	case RowWarn:
		return ColWarn
	case RowDanger:
		return ColDanger
	default:
		return ColTextMuted
	}
}

// tableRowTint 行底色，优先级：选中 > 悬停 > 行状态 > 斑马纹。
// tableRowTint 行底色：当前选中行（active）> 勾选行（selected）> 行状态 > 斑马纹。
// active 是「点击选中的那一行」，用主色淡底把整行提出来；selected 是勾选框的多选态。
func tableRowTint(row int, state RowState, selected, active, hovered bool, style TableSelectStyle) any {
	if active {
		a := float32(0.16)
		if hovered {
			a = 0.22
		}
		return tableAlpha(ColPrimary, a)
	}
	if selected && style != TableSelectBar {
		a := float32(0.16)
		if hovered {
			a = 0.24 // 选中行再悬停：加深一档，给出反馈
		}
		return tableAlpha(ColPrimary, a)
	}
	switch state {
	case RowOk:
		return tableAlpha(ColSuccess, 0.10)
	case RowWarn:
		return tableAlpha(ColWarn, 0.13)
	case RowDanger:
		return tableAlpha(ColDanger, 0.13)
	case RowDisabled:
		return tableAlpha(ColTextMuted, 0.08)
	}
	if hovered {
		if selected { // Bar 样式下选中行也要有悬停反馈
			return tableAlpha(ColPrimary, 0.10)
		}
		return ColBgSoft
	}
	// 常态交给卡片底色（行不再铺不透明底，否则整块变色看不见）；斑马纹用
	// 主题文字色 3% 轻叠，深浅主题都自适应。
	if row%2 == 1 {
		return tableAlpha(ColText, 0.03)
	}
	return "transparent"
}

// tableRowBars 行左侧竖条：选中条（主色）在前，状态条（成功/警告/危险）在后。
// 竖条挂在包住整行的 Stack 上，坐标原点就是行的左上角，所以从 x=0 开始；
// 不能再用内边距补偿的负偏移，否则会跑到表格外被裁掉（历史 bug）。
func tableRowBars(state RowState, selected, active bool, h float32) []*Node {
	var bars []*Node
	x := float32(0)
	if selected || active {
		bars = append(bars, Box().St(St().W(3).H(h).AbsTL(x, 0).
			BgC(ColPrimary).NoFocusRing()))
		x += 3
	}
	if state != RowNormal && state != RowDisabled {
		bars = append(bars, Box().St(St().W(3).H(h).AbsTL(x, 0).
			BgC(tableStateColor(state)).NoFocusRing()))
	}
	return bars
}

// TableVConfig 虚拟表格参数。
type TableVConfig struct {
	Key     string
	Headers []string
	// Widths 列宽；0 表示弹性列（均分剩余宽度）。
	Widths []float32
	RowH   float32
	Height float32
	Count  int
	// Row 构建第 i 行单元格（数量与 Headers 对齐）。
	Row func(i int) []*Node
	// Groups 非空时按分组展示（可折叠）。
	Groups []TableGroup
	// Footer 合计行内容。
	Footer []*Node
	// Resizable 允许拖拽表头分隔条调整列宽（持久化到偏好）。
	Resizable bool
	// SortCol / SortAsc 当前排序列（-1 表示无）；OnSort 点击表头时回调。
	SortCol int
	SortAsc bool
	OnSort  func(col int)
	OnRow   func(i int)

	// ---- 行选中（单选）----
	// Selectable 点击某行即把它标成「当前行」，整行换主色淡底 + 左侧主色条，
	// 与勾选框的多选互不影响。用 TableActiveRow 读、SetTableActiveRow 改写。
	Selectable bool

	// ---- 多选 ----
	// Checkable 显示复选框列（表头为全选 / 半选）；选中集合按 Key 由组件维护，
	// 可用 TableSelectedRows 取回、SetTableSelectedRows / ClearTableSelection 改写。
	Checkable bool
	// OnCheck 单行勾选回调；OnCheckAll 全选回调（在单行回调之前触发）。
	OnCheck    func(i int, checked bool)
	OnCheckAll func(checked bool)
	// SelectStyle 选中行样式：TableSelectTint（默认：淡主色底 + 左侧主色条）/
	// TableSelectBar（只画左侧主色条，保留行状态色与斑马纹底色）。
	SelectStyle TableSelectStyle

	// ---- 行样式 ----
	// RowState 行状态回调（nil = 全部 RowNormal）。
	RowState func(i int) RowState

	// ---- 列筛选 / 列显隐 ----
	// Filters 列筛选可选值：Filters[col] 非空时该列表头出现筛选按钮。
	Filters [][]string
	// OnFilter 筛选值变化后回调（用 TableFilterValues 取当前勾选值重算数据）。
	OnFilter func(col int)
	// ColMenu 表头右侧显示「列显隐」按钮。
	ColMenu bool

	// ---- 冻结列 / 横向翻列 ----
	// FreezeCols 左侧冻结列数（>0 时表头出现 ◀ ▶ 翻列按钮，冻结列始终可见）。
	FreezeCols int

	// ---- 单元格编辑 ----
	// Editable 双击单元格进入编辑；CellValue 读当前文本，OnEdit 提交（回车）。
	Editable  bool
	CellValue func(i, col int) string
	OnEdit    func(i, col int, value string)
	// ColAlign 列级文本对齐（长度不足的列按 AlignStart，表格右对齐金额常用）。
	ColAlign []Align
	// Keyboard 键盘导航：点击单元格 / 行把焦点交给表格后，↑↓ 换行、←→ 换列
	// （只在可见列间移动），Enter 进入编辑（Editable 时）或触发 OnRow，
	// 活动单元格会自动滚动到可视区。默认关闭。
	Keyboard bool

	// ---- 空态 / 加载态 ----
	// EmptyText 无数据文案（Count == 0 时展示，默认「暂无数据」）。
	EmptyText string
	// Loading 加载态：展示 SkeletonRows 行骨架屏（默认 8 行）。
	Loading      bool
	SkeletonRows int

	// ---- 导出 ----
	// Export 建表时登记的数据提供者，供 TableExportCSV / TableCopyTSV 使用。
	Export func() (headers []string, rows [][]string)
}

// tableSelState 多选状态：all 为真时 set 记录「被取消选中」的行。
type tableSelState struct {
	all bool
	set map[int]bool
}

func (s *tableSelState) has(i int) bool {
	if s == nil {
		return false
	}
	if s.all {
		return !s.set[i]
	}
	return s.set[i]
}

func (s *tableSelState) count(total int) int {
	if s == nil {
		return 0
	}
	if s.all {
		if n := total - len(s.set); n > 0 {
			return n
		}
		return 0
	}
	n := 0
	for i := range s.set {
		if i >= 0 && i < total {
			n++
		}
	}
	return n
}

func (s *tableSelState) toggle(i int) { s.set[i] = !s.set[i] }

var (
	// 表格增强状态（按 cfg.Key 隔离）。
	tableSel       = map[string]*tableSelState{}
	tableHover     = map[string]int{}
	tableActive    = map[string]int{}
	tablePanel     = map[string]string{}
	tableColOff    = map[string]int{}
	tableHidden    = map[string]map[int]bool{}
	tableFilterSel = map[string]map[int]map[string]bool{}
	tableEditCell  = map[string][2]int{}
	tableEditVal   = map[string]string{}
	tableEditPend  = map[string]bool{}
	tableFocusCell = map[string][2]int{}
	tableClickAt   = map[string]float32{}
	tableClickCell = map[string][2]int{}
	tableExporters = map[string]func() ([]string, [][]string){}
)

// ---- 选中集合 ----

func tableSelFor(key string) *tableSelState {
	s := tableSel[key]
	if s == nil {
		s = &tableSelState{set: map[int]bool{}}
		tableSel[key] = s
	}
	if s.set == nil {
		s.set = map[int]bool{}
	}
	return s
}

// TableSelectedRows 返回当前选中行下标（升序）。
func TableSelectedRows(key string) []int {
	s := tableSel[key]
	if s == nil {
		return nil
	}
	out := make([]int, 0, len(s.set))
	if s.all {
		// all 语义下 set 存的是反选行，这里只能返回反选行，供调用方配合
		// TableSelectedCount 判断「全选减少几行」。
		for i := range s.set {
			if s.set[i] {
				out = append(out, i)
			}
		}
	} else {
		for i := range s.set {
			if s.set[i] {
				out = append(out, i)
			}
		}
	}
	sortInts(out)
	return out
}

// TableSelectedCount 返回选中行数（total 用于全选态换算）。
func TableSelectedCount(key string, total int) int { return tableSel[key].count(total) }

// TableSelectedIndices 返回选中行的具体下标（升序；全选态按 total 展开反选集，
// 批量操作直接用它遍历即可，不必关心是否处于「全选」）。
func TableSelectedIndices(key string, total int) []int {
	s := tableSel[key]
	if s == nil {
		return nil
	}
	out := make([]int, 0, total)
	for i := 0; i < total; i++ {
		if s.has(i) {
			out = append(out, i)
		}
	}
	return out
}

// TableActiveRow 当前选中行（Selectable 点击 / 键盘移动的那一行），没有返回 -1。
func TableActiveRow(key string) int {
	if r, ok := tableActive[key]; ok {
		return r
	}
	return -1
}

// SetTableActiveRow 设置当前选中行（-1 清除）。整行会换主色淡底 + 左侧主色条。
func SetTableActiveRow(key string, row int) {
	if row < 0 {
		delete(tableActive, key)
	} else {
		tableActive[key] = row
	}
	RequestRedraw()
}

// SetTableSelectedRows 用给定行下标覆盖选中集合。
func SetTableSelectedRows(key string, rows []int) {
	s := tableSelFor(key)
	s.all = false
	s.set = map[int]bool{}
	for _, i := range rows {
		s.set[i] = true
	}
	RequestRedraw()
}

// ClearTableSelection 清空勾选，并把当前选中行一起复位。
func ClearTableSelection(key string) {
	if s := tableSel[key]; s != nil {
		s.all = false
		s.set = map[int]bool{}
	}
	delete(tableActive, key)
	RequestRedraw()
}

// ---- 列筛选 ----

func tableFilterOn(key string, col int) map[string]bool {
	byCol := tableFilterSel[key]
	if byCol == nil {
		byCol = map[int]map[string]bool{}
		tableFilterSel[key] = byCol
	}
	set := byCol[col]
	if set == nil {
		set = map[string]bool{}
		byCol[col] = set
	}
	return set
}

// TableFilterValues 返回某列已勾选的筛选项（无筛选时返回 nil）。
func TableFilterValues(key string, col int) []string {
	set := tableFilterSel[key][col]
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for v, on := range set {
		if on {
			out = append(out, v)
		}
	}
	sortStrings(out)
	return out
}

// SetTableFilterValues 设置某列筛选项（传 nil / 空 = 清除该列筛选）。
func SetTableFilterValues(key string, col int, vals []string) {
	set := tableFilterOn(key, col)
	for k := range set {
		delete(set, k)
	}
	for _, v := range vals {
		set[v] = true
	}
	RequestRedraw()
}

// ---- 列显隐 ----

// TableColumnHidden 某列是否被隐藏。
func TableColumnHidden(key string, col int) bool { return tableHidden[key][col] }

// SetTableColumnHidden 设置某列显隐。
func SetTableColumnHidden(key string, col int, hidden bool) {
	m := tableHidden[key]
	if m == nil {
		m = map[int]bool{}
		tableHidden[key] = m
	}
	if hidden {
		m[col] = true
	} else {
		delete(m, col)
	}
	RequestRedraw()
}

// ---- 横向翻列 ----

// TableColOffset 返回冻结列之后被翻过的列数。
func TableColOffset(key string) int { return tableColOff[key] }

// SetTableColOffset 设置冻结列之后的翻列起点。
func SetTableColOffset(key string, n int) {
	if n < 0 {
		n = 0
	}
	tableColOff[key] = n
	RequestRedraw()
}

// ---- 单元格编辑 ----

// TableStartEdit 让某单元格进入编辑态（需 Editable 且 OnEdit 非空）。
func TableStartEdit(key string, row, col int) {
	tableEditCell[key] = [2]int{row, col}
	tableClickCell[key] = [2]int{row, col}
	// 清掉该单元格上次残留的编辑值：否则再次双击回显的是上一次的输入，
	// 回车就把旧值写回去，看起来像「数据丢了 / 改不动」。
	delete(tableEditVal, fmt.Sprintf("%s-e-%d-%d", key, row, col))
	// 焦点直接交给输入框（由组件负责，调用方不必再 SetFocus）。
	SetFocus(fmt.Sprintf("%s-e-%d-%d", key, row, col))
	tableEditPend[key] = true
	RequestRedraw()
}

// TableStopEdit 退出编辑态（不提交）。
func TableStopEdit(key string) {
	delete(tableEditCell, key)
	delete(tableClickCell, key)
	delete(tableEditPend, key)
	for k := range tableEditVal {
		if len(k) >= len(key) && k[:len(key)] == key {
			delete(tableEditVal, k)
		}
	}
	RequestRedraw()
}

// TableEditing 返回正在编辑的单元格。
func TableEditing(key string) (row, col int, ok bool) {
	e, has := tableEditCell[key]
	if !has {
		return 0, 0, false
	}
	return e[0], e[1], true
}

// TableFocusCell 返回键盘导航的活动单元格（未设置过时 ok 为 false）。
func TableFocusCell(key string) (row, col int, ok bool) {
	e, has := tableFocusCell[key]
	if !has {
		return 0, 0, false
	}
	return e[0], e[1], true
}

// SetTableFocusCell 设置活动单元格并把键盘焦点交给表格（Keyboard 开启时生效）。
func SetTableFocusCell(key string, row, col int) {
	if row < 0 {
		row = 0
	}
	if col < 0 {
		col = 0
	}
	tableFocusCell[key] = [2]int{row, col}
	SetFocus(key)
	RequestRedraw()
}

// TableResetState 清掉某张表的全部增强状态（换数据源 / 重建表格时调用）。
func TableResetState(key string) {
	delete(tableSel, key)
	delete(tableHover, key)
	delete(tableActive, key)
	delete(tablePanel, key)
	delete(tableColOff, key)
	delete(tableHidden, key)
	delete(tableFilterSel, key)
	delete(tableEditCell, key)
	delete(tableClickAt, key)
	delete(tableClickCell, key)
	delete(tableExporters, key)
}

// tableHeaderPanelKind 表头下拉面板类型。
const (
	tablePanelCols   = "cols"
	tablePanelFilter = "filter:"
)

// tableChip 面板里的胶囊勾选项。
func tableChip(label string, on bool, onTap func()) *Node {
	var bg any = ColRow
	var stroke any = ColStroke
	fg, mark := ColTextMuted, ""
	if on {
		bg, fg, stroke, mark = tableAlpha(ColPrimary, 0.18), ColText, ColPrimary, "✓ "
	}
	n := Row(Text(mark + label).St(St().Text(11.5, 500, fg))).
		St(St().PadXY(10, 5).R(8).BgC(bg).Stroke(1, stroke)).AlignTo(AlignCenter)
	return n.Tap(func() {
		if onTap != nil {
			onTap()
		}
		RequestRedraw()
	})
}

// tableCheckBox 表格复选（checked / half 半选）。
func tableCheckBox(checked, half bool, onTap func()) *Node {
	box, stroke, mark := ColBgSoft, ColStroke, ""
	if checked || half {
		box, stroke = ColPrimary, "#8b93ff"
		mark = "√"
		if half {
			mark = "−"
		}
	}
	ind := Stack(
		Box().St(St().AbsFill().R(5).BgC(box).Stroke(1.5, stroke)),
		Text(mark).St(St().AbsFill().Text(11, 700, "#ffffff").CenterYOn().TAlign(AlignCenter)),
	).St(St().W(17).H(17))
	n := Row(ind).St(St().W(26).H(17)).AlignTo(AlignCenter)
	return n.Tap(func() {
		if onTap != nil {
			onTap()
		}
		RequestRedraw()
	})
}

// tableNavBtn 表头 ◀ ▶ 翻列按钮。
func tableNavBtn(glyph string, onTap func()) *Node {
	n := Text(glyph).St(St().Text(10, 600, ColTextMuted).PadXY(5, 3).R(6).BgC(ColBgSoft))
	return n.Tap(func() {
		if onTap != nil {
			onTap()
		}
		RequestRedraw()
	})
}

// tableHeaderPanel 渲染表头下拉面板（列显隐 / 列筛选）。
func tableHeaderPanel(cfg TableVConfig, panel string) *Node {
	wrap := Wrap().St(St().GapOf(8).PadXY(14, 10).BgC(ColBgSoft)).K(cfg.Key + "-hdpanel")
	if panel == tablePanelCols {
		for i, h := range cfg.Headers {
			col := i
			label := h
			if label == "" {
				label = fmt.Sprintf("第 %d 列", col+1)
			}
			on := !TableColumnHidden(cfg.Key, col)
			wrap.Add(tableChip(label, on, func() {
				SetTableColumnHidden(cfg.Key, col, on)
			}))
		}
		wrap.Add(tableChip("完成", false, func() { delete(tablePanel, cfg.Key) }))
		return wrap
	}

	col := 0
	if n, err := fmt.Sscanf(panel, tablePanelFilter+"%d", &col); n != 1 || err != nil {
		col = 0
	}
	if col < 0 || col >= len(cfg.Filters) {
		return wrap
	}
	sel := tableFilterSel[cfg.Key][col]
	for _, v := range cfg.Filters[col] {
		val := v
		on := sel[val]
		wrap.Add(tableChip(val, on, func() {
			set := tableFilterOn(cfg.Key, col)
			if on {
				delete(set, val)
			} else {
				set[val] = true
			}
			if cfg.OnFilter != nil {
				cfg.OnFilter(col)
			}
		}))
	}
	wrap.Add(tableChip("全部", false, func() {
		set := tableFilterOn(cfg.Key, col)
		for k := range set {
			delete(set, k)
		}
		if cfg.OnFilter != nil {
			cfg.OnFilter(col)
		}
	}))
	wrap.Add(tableChip("完成", false, func() { delete(tablePanel, cfg.Key) }))
	return wrap
}

// tableSkeletonRow 加载骨架行。
func tableSkeletonRow(cfg TableVConfig, widths []float32, vis []int, i int) *Node {
	bg := ColRow
	if i%2 == 1 {
		bg = ColRowAlt
	}
	r := Row().St(St().GapOf(10).PadXY(14, 0).H(cfg.RowH).BgC(bg)).AlignTo(AlignCenter)
	if cfg.Checkable {
		r.Add(Box().St(St().W(17).H(17).R(5).BgC(ColBgSoft)))
	}
	for _, ci := range vis {
		w := float32(0)
		if ci < len(widths) {
			w = widths[ci]
		}
		bar := Box().St(St().H(10).R(5).BgC(ColStroke))
		if w > 0 {
			bar.St(St().W(w * 0.55))
		} else {
			bar.Grow(1)
		}
		r.Add(bar)
	}
	return r
}

// tableFrozenCount 冻结列数（夹紧到列数范围内）。
func tableFrozenCount(cfg TableVConfig) int {
	f := cfg.FreezeCols
	if f < 0 {
		f = 0
	}
	if f > len(cfg.Headers) {
		f = len(cfg.Headers)
	}
	return f
}

// tableVisibleCols 当前可见列（原始列下标，按显示顺序）与翻列状态。
func tableVisibleCols(cfg TableVConfig) (vis []int, colOff, maxOff int) {
	hidden := tableHidden[cfg.Key]
	frozen := tableFrozenCount(cfg)
	vis = make([]int, 0, len(cfg.Headers))
	for i := 0; i < frozen; i++ {
		if !hidden[i] {
			vis = append(vis, i)
		}
	}
	rest := make([]int, 0, len(cfg.Headers))
	for i := frozen; i < len(cfg.Headers); i++ {
		if !hidden[i] {
			rest = append(rest, i)
		}
	}
	maxOff = len(rest) - 1
	if maxOff < 0 {
		maxOff = 0
	}
	colOff = tableColOff[cfg.Key]
	if colOff < 0 {
		colOff = 0
	}
	if colOff > maxOff {
		colOff = maxOff
	}
	tableColOff[cfg.Key] = colOff
	if colOff > 0 && colOff < len(rest) {
		vis = append(vis, rest[colOff:]...)
	} else {
		vis = append(vis, rest...)
	}
	return vis, colOff, maxOff
}

// tableEntryOfRow 数据行号 → 条目下标（分组头各占一个条目；折叠组按展开估算）。
func tableEntryOfRow(cfg TableVConfig, row int) int {
	if len(cfg.Groups) == 0 {
		return row
	}
	idx := 0
	for _, g := range cfg.Groups {
		n := g.Count
		if g.Start+n > cfg.Count {
			n = cfg.Count - g.Start
		}
		if n < 0 {
			n = 0
		}
		idx++ // 组头
		if row < g.Start+n {
			return idx + (row - g.Start)
		}
		idx += n
	}
	return idx
}

// tableScrollRowIntoView 把数据行滚动到可视区（键盘导航跟随光标）。
func tableScrollRowIntoView(cfg TableVConfig, row int) {
	step := cfg.RowH
	if step <= 0 {
		step = 40
	}
	h := cfg.Height
	if h <= 0 {
		h = 420
	}
	y := float32(tableEntryOfRow(cfg, row)) * step
	off := ScrollOffset(cfg.Key)
	if y < off {
		ScrollTo(cfg.Key, y)
		return
	}
	if y+step > off+h {
		ScrollTo(cfg.Key, y+step-h)
	}
}

// tableKeyNav 键盘导航：↑↓ 换行、←→ 换列（只在可见列间移动），
// Enter 进入编辑（Editable 且有 OnEdit）或触发行点击。
func tableKeyNav(cfg TableVConfig, k uint32) {
	if cfg.Count <= 0 || !cfg.Keyboard {
		return
	}
	cell, has := tableFocusCell[cfg.Key]
	if !has {
		cell = [2]int{0, 0}
	}
	row, col := cell[0], cell[1]
	vis, _, _ := tableVisibleCols(cfg)
	if len(vis) == 0 {
		return
	}
	colIdx := 0
	for i, c := range vis {
		if c == col {
			colIdx = i
			break
		}
	}
	switch k {
	case VK_UP:
		row--
	case VK_DOWN:
		row++
	case VK_LEFT:
		if colIdx > 0 {
			colIdx--
		}
	case VK_RIGHT:
		if colIdx < len(vis)-1 {
			colIdx++
		}
	case VK_RETURN:
		if cfg.Editable && cfg.OnEdit != nil {
			TableStartEdit(cfg.Key, row, col)
			SetFocus(fmt.Sprintf("%s-e-%d-%d", cfg.Key, row, col))
		} else if cfg.OnRow != nil {
			cfg.OnRow(row)
		}
		RequestRedraw()
		return
	default:
		return
	}
	if row < 0 {
		row = 0
	}
	if row >= cfg.Count {
		row = cfg.Count - 1
	}
	col = vis[colIdx]
	tableFocusCell[cfg.Key] = [2]int{row, col}
	tableScrollRowIntoView(cfg, row)
	RequestRedraw()
}

// TableV 虚拟表格（只渲染可见行）。
func TableV(cfg TableVConfig) *Node {
	if cfg.Key == "" {
		cfg.Key = "tablev"
	}
	if cfg.RowH <= 0 {
		cfg.RowH = 40
	}
	if cfg.Height <= 0 {
		cfg.Height = 420
	}
	if cfg.Export != nil {
		tableExporters[cfg.Key] = cfg.Export
	}
	widths := tableWidths[cfg.Key]
	if len(widths) != len(cfg.Headers) {
		widths = append([]float32{}, cfg.Widths...)
		for len(widths) < len(cfg.Headers) {
			widths = append(widths, 0)
		}
		widths = widths[:len(cfg.Headers)]
		tableWidths[cfg.Key] = widths
	}

	// 条目 = 分组头 + 数据行。这里只建「条目下标 → 条目」的映射，
	// 不再每帧按 Count 预分配并填充整个 entries。
	type entry struct {
		row     int
		group   int
		isGroup bool
	}
	coll := tableCollaps[cfg.Key]
	if coll == nil {
		coll = map[int]bool{}
		tableCollaps[cfg.Key] = coll
	}
	// groupOf[gi] = 第 gi 个分组头在条目中的下标；groupRows[gi] = 该组数据行数。
	var groupOf []int
	var groupRows []int
	total := cfg.Count
	if len(cfg.Groups) > 0 {
		groupOf = make([]int, len(cfg.Groups))
		groupRows = make([]int, len(cfg.Groups))
		total = 0
		for gi, g := range cfg.Groups {
			n := g.Start + g.Count
			if n > cfg.Count {
				n = cfg.Count
			}
			n -= g.Start
			if n < 0 {
				n = 0
			}
			groupOf[gi] = total
			groupRows[gi] = n
			total++
			if !coll[gi] {
				total += n
			}
		}
	}
	// entryAt 按条目下标取条目；只对可见窗口内调用。
	entryAt := func(idx int) entry {
		if len(cfg.Groups) == 0 {
			return entry{row: idx, group: -1}
		}
		gi := 0
		for gi+1 < len(groupOf) && groupOf[gi+1] <= idx {
			gi++
		}
		if idx == groupOf[gi] {
			return entry{group: gi, isGroup: true, row: cfg.Groups[gi].Start}
		}
		return entry{row: cfg.Groups[gi].Start + (idx - groupOf[gi] - 1), group: gi}
	}

	// 可见列：冻结列固定在最左，其余列按翻列起点截取（隐藏列跳过）。
	vis, colOff, maxOff := tableVisibleCols(cfg)
	frozen := tableFrozenCount(cfg)

	// 表头（可拖拽列宽 / 排序 / 筛选 / 翻列 / 列显隐）
	// hdrCellH 表头单元格内容高度（表头总高 = 它 + 上下内边距）。
	const hdrCellH float32 = 20
	header := Row().St(St().GapOf(10).PadXY(14, 9).BgC(tableAlpha(ColText, 0.06))).AlignTo(AlignCenter)
	sel := tableSel[cfg.Key]
	if cfg.Checkable {
		n := sel.count(cfg.Count)
		all := n > 0 && n >= cfg.Count
		header.Add(tableCheckBox(all, n > 0 && !all, func() {
			s := tableSelFor(cfg.Key)
			s.all = !all
			s.set = map[int]bool{}
			if cfg.OnCheckAll != nil {
				cfg.OnCheckAll(s.all)
			}
		}))
	}
	for _, ci := range vis {
		col := ci
		label := cfg.Headers[ci]
		if cfg.OnSort != nil && ci == cfg.SortCol {
			if cfg.SortAsc {
				label += " ▲"
			} else {
				label += " ▼"
			}
		}
		hst := St().Text(11.5, 600, ColTextMuted)
		if ci < len(cfg.ColAlign) {
			hst.TAlign(cfg.ColAlign[ci])
		}
		txt := Text(label).St(hst)
		if cfg.OnSort != nil {
			txt.Tap(func() {
				cfg.OnSort(col)
				RequestRedraw()
			})
		}
		var cell *Node = txt
		if col < len(cfg.Filters) && len(cfg.Filters[col]) > 0 {
			glyph, gcolor := "▾", ColTextMuted
			if len(TableFilterValues(cfg.Key, col)) > 0 {
				glyph, gcolor = "▾•", ColPrimary
			}
			fb := Text(glyph).St(St().Text(9.5, 600, gcolor).PadXY(3, 2))
			fb.K(fmt.Sprintf("%s-f-%d", cfg.Key, col)).Tap(func() {
				if tablePanel[cfg.Key] == fmt.Sprintf("%s%d", tablePanelFilter, col) {
					delete(tablePanel, cfg.Key)
				} else {
					tablePanel[cfg.Key] = fmt.Sprintf("%s%d", tablePanelFilter, col)
				}
				RequestRedraw()
			})
			cell = Row(txt, fb).St(St().GapOf(4)).AlignTo(AlignCenter)
		}
		if cfg.Resizable {
			handle := Box().St(St().W(6).H(hdrCellH).AbsTR(-8, 0).BgC("transparent").
				NoFocusRing())
			handle.K(fmt.Sprintf("%s-resize-%d", cfg.Key, col))
			handle.OnPress = func() {
				tableDragCol[cfg.Key] = col
				mx, _ := MousePos()
				tableDragX[cfg.Key] = mx
				if col < len(widths) {
					tableDragW[cfg.Key] = widths[col]
				}
			}
			handle.OnDrag = func(_, _ float32) {
				mx, _ := MousePos()
				if tableDragCol[cfg.Key] != col {
					return
				}
				nw := tableDragW[cfg.Key] + (mx - tableDragX[cfg.Key])
				if nw < 60 {
					nw = 60
				}
				widths[col] = nw
				SetPrefFloat(fmt.Sprintf("table.%s.w%d", cfg.Key, col), nw)
				RequestRedraw()
			}
			handle.OnDragEnd = func() {
				tableDragCol[cfg.Key] = -1
			}
			cell = Stack(cell, handle)
		}
		// 宽度 / 弹性必须落在「最终节点」上：Resizable 会把单元格再包一层 Stack，
		// 先设宽度后包裹会把宽度丢掉——表头弹性列会缩成标题自身的宽度，
		// 后面的列整体左移，看起来就是「表头跟表格不匹配」。
		cell.St(St().H(hdrCellH))
		if col < len(widths) && widths[col] > 0 {
			cell.St(St().W(widths[col]))
		} else {
			cell.Grow(1)
		}
		header.Add(cell)
	}
	// 表头右侧工具（翻列 / 列显隐）绝对定位叠在表头上，不参与 Row 布局：
	// 一旦当成普通子节点塞进表头行，它就会吃掉弹性列的宽度，
	// 表头与数据列整体错位（历史 bug）。
	var headTools []*Node
	if frozen > 0 && (colOff > 0 || colOff < maxOff) {
		var nav []*Node
		if colOff > 0 {
			nav = append(nav, tableNavBtn("◀", func() { SetTableColOffset(cfg.Key, colOff-1) }))
		}
		if colOff < maxOff {
			nav = append(nav, tableNavBtn("▶", func() { SetTableColOffset(cfg.Key, colOff+1) }))
		}
		headTools = append(headTools, nav...)
	}
	if cfg.ColMenu {
		gear := Text("⚙").St(St().Text(12, 600, ColTextMuted).PadXY(5, 2).R(6))
		gear.K(cfg.Key + "-colmenu").Tap(func() {
			if tablePanel[cfg.Key] == tablePanelCols {
				delete(tablePanel, cfg.Key)
			} else {
				tablePanel[cfg.Key] = tablePanelCols
			}
			RequestRedraw()
		})
		headTools = append(headTools, gear)
	}
	if len(headTools) > 0 {
		tools := Row(headTools...).St(St().GapOf(2).AbsTR(6, 10))
		header = Stack(header, tools)
	}

	// selectRow 把某行设为「当前选中行」（Selectable 时整行换主色淡底）。
	selectRow := func(row int) {
		if !cfg.Selectable {
			return
		}
		if tableActive[cfg.Key] == row {
			return
		}
		tableActive[cfg.Key] = row
	}

	// focusRow 点击时把键盘焦点交给表格并记住活动单元格（col<0 表示沿用原列）。
	// 行选中与键盘焦点无关，所以 selectRow 放在 Keyboard 早退之前。
	focusRow := func(row, col int) {
		selectRow(row)
		if !cfg.Keyboard {
			return
		}
		cur, has := tableFocusCell[cfg.Key]
		if col < 0 {
			col = 0
			if has {
				col = cur[1]
			}
		}
		tableFocusCell[cfg.Key] = [2]int{row, col}
		SetFocus(cfg.Key)
	}

	// 行窗口
	step := cfg.RowH
	var items []*Node
	if cfg.Loading {
		n := cfg.SkeletonRows
		if n <= 0 {
			n = 8
		}
		for i := 0; i < n; i++ {
			items = append(items, tableSkeletonRow(cfg, widths, vis, i))
		}
	} else {
		off := ScrollOffset(cfg.Key)
		first, last := VListVisible(total, off, cfg.Height, step, 4)
		if first > 0 {
			items = append(items, Box().St(St().H(float32(first)*step)))
		}
		for i := first; i < last; i++ {
			e := entryAt(i)
			if e.isGroup {
				g := cfg.Groups[e.group]
				arrow := "▾"
				if coll != nil && coll[e.group] {
					arrow = "▸"
				}
				gi := e.group
				row := Row(
					Text(arrow).St(St().Text(11, 600, ColTextMuted)),
					Text(fmt.Sprintf("%s (%d)", g.Label, g.Count)).St(St().Text(12, 600, ColText)),
				).St(St().GapOf(8).PadXY(14, 0).H(step - 4).BgC(ColBgSoft).R(6)).
					AlignTo(AlignCenter)
				row.K(fmt.Sprintf("%s-g-%d", cfg.Key, gi)).Tap(func() {
					if coll == nil {
						coll = map[int]bool{}
						tableCollaps[cfg.Key] = coll
					}
					coll[gi] = !coll[gi]
					RequestRedraw()
				})
				items = append(items, row)
				continue
			}
			idx := e.row
			var cells []*Node
			if cfg.Row != nil {
				cells = cfg.Row(idx)
			}
			state := RowNormal
			if cfg.RowState != nil {
				state = cfg.RowState(idx)
			}
			// 行底色优先级：当前选中行 > 勾选行 > 行状态 > 斑马纹。
			// 旧的「活动单元格 2px 描边」已去掉：那圈边框看着像表格边框，
			// 现在用整行变色表示当前行。
			// 注意必须用 ok 判断：map 缺 key 时下标返回 0，会把第 0 行误判成
			// 当前行 / 悬停行（历史 bug：第 0 行一直是悬停色）。
			selected := cfg.Checkable && sel.has(idx)
			active := false
			if cfg.Selectable {
				if ar, ok := tableActive[cfg.Key]; ok && ar == idx {
					active = true
				}
			}
			hovered := false
			if hr, ok := tableHover[cfg.Key]; ok && hr == idx {
				hovered = true
			}
			tint := tableRowTint(idx, state, selected, active, hovered, cfg.SelectStyle)
			r := Row().St(St().GapOf(10).PadXY(14, 0).H(step).BgC(tint)).AlignTo(AlignCenter)
			if state == RowDisabled {
				r.St(St().Fade(0.55))
			}
			if cfg.Checkable {
				r.Add(tableCheckBox(sel.has(idx), false, func() {
					s := tableSelFor(cfg.Key)
					s.toggle(idx)
					if cfg.OnCheck != nil {
						cfg.OnCheck(idx, s.has(idx))
					}
				}))
			}
			for _, ci := range vis {
				var c *Node
				if ci < len(cells) {
					c = cells[ci]
				}
				if c == nil {
					c = Text("—").St(St().Text(12, 400, ColTextMuted))
				}
				w := float32(0)
				if ci < len(widths) {
					w = widths[ci]
				}
				if w > 0 {
					c.St(St().W(w))
				} else {
					c.Grow(1)
				}
				if ci < len(cfg.ColAlign) && cfg.ColAlign[ci] != AlignStart {
					c.St(St().TAlign(cfg.ColAlign[ci]))
				}
				if cfg.Editable && cfg.OnEdit != nil {
					if ec, ok := tableEditCell[cfg.Key]; ok && ec[0] == idx && ec[1] == ci {
						val := ""
						if cfg.CellValue != nil {
							val = cfg.CellValue(idx, ci)
						}
						ekey := fmt.Sprintf("%s-e-%d-%d", cfg.Key, idx, ci)
						col := ci
						if _, has := tableEditVal[ekey]; !has {
							tableEditVal[ekey] = val
						}
						// commit 提交并收尾：清编辑态 / 清编辑值 / 焦点还给表格，
						// 这样连续编辑下一格时键盘导航仍然可用。
						commit := func() {
							v := tableEditVal[ekey]
							delete(tableEditCell, cfg.Key)
							delete(tableEditVal, ekey)
							delete(tableEditPend, cfg.Key)
							if cfg.CellValue == nil || v != cfg.CellValue(idx, col) {
								cfg.OnEdit(idx, col, v)
							}
							SetFocus(cfg.Key)
							RequestRedraw()
						}
						// 失焦处理：焦点被清空（按 Esc）＝取消，不写回；焦点跑到别处
						// （点了其它格子 / 其它控件）＝提交，像电子表格那样。
						// 刚创建的那一帧焦点可能还没切过来，用 tableEditPend 放行一次。
						if tableEditPend[cfg.Key] {
							delete(tableEditPend, cfg.Key)
						} else if fk := FocusedKey(); fk == "" {
							delete(tableEditCell, cfg.Key)
							delete(tableEditVal, ekey)
							delete(tableEditPend, cfg.Key)
							RequestRedraw()
						} else if fk != ekey {
							commit()
						}
						// 编辑框高度收到行高以内（默认 38 会顶破行、看起来像错行）。
						eh := step - 8
						if eh < 20 {
							eh = 20
						}
						c = InputH(ekey, tableEditVal[ekey], "", eh, func(v string) {
							tableEditVal[ekey] = v
							RequestRedraw()
						})
						inputSubmit[ekey] = commit
						// 输入框自身是 Wp(100)（占满父宽），直接塞进表格行会按
						// 「父宽 100%」算成 0 宽（肉眼＝双击没反应），必须再包一层
						// 定宽容器把列宽给出去。
						if w > 0 {
							c = Box(c).St(St().W(w))
						} else {
							c = Box(c).Grow(1)
						}
					} else {
						c.K(fmt.Sprintf("%s-c-%d-%d", cfg.Key, idx, ci)).Tap(func() {
							now := AnimTime()
							last, has := tableClickAt[cfg.Key]
							prev := tableClickCell[cfg.Key]
							if has && now-last <= 0.4 && prev[0] == idx && prev[1] == ci {
								TableStartEdit(cfg.Key, idx, ci)
								SetFocus(fmt.Sprintf("%s-e-%d-%d", cfg.Key, idx, ci))
								return
							}
							tableClickAt[cfg.Key] = now
							tableClickCell[cfg.Key] = [2]int{idx, ci}
							focusRow(idx, ci)
							if cfg.OnRow != nil {
								cfg.OnRow(idx)
							}
							RequestRedraw()
						})
					}
				} else {
					// 非编辑模式也给单元格挂 Key：布局 dump / 测试 / 调试都好定位。
					c.K(fmt.Sprintf("%s-c-%d-%d", cfg.Key, idx, ci))
				}
				r.Add(c)
			}
			// 选中条 / 状态条浮在最左（不参与布局，避免挤动单元格）。
			// 必须先把 Stack 拼好、再挂 Key / 点击 / 悬停：一旦外层换成 Stack，
			// 挂在里面 Row 上的回调就再也命中不到（点击与悬停会整行失效）。
			if bars := tableRowBars(state, selected, active, step); len(bars) > 0 {
				r = Stack(append([]*Node{r}, bars...)...)
			}
			r.K(fmt.Sprintf("%s-r-%d", cfg.Key, idx))
			if cfg.OnRow != nil && !cfg.Editable {
				r.Tap(func() {
					focusRow(idx, -1)
					cfg.OnRow(idx)
					RequestRedraw()
				})
			} else {
				// 留一个空点击：hitInteractive 只认带回调的节点，否则悬停高亮
				// 永远停在表格外层容器上；同时让点击把键盘焦点交给表格。
				r.Tap(func() { focusRow(idx, -1) })
			}
			r.OnHover = func(hover bool) {
				if hover {
					tableHover[cfg.Key] = idx
				} else if tableHover[cfg.Key] == idx {
					delete(tableHover, cfg.Key)
				}
				RequestRedraw()
			}
			items = append(items, r)
		}
		if rest := total - last; rest > 0 {
			items = append(items, Box().St(St().H(float32(rest)*step)))
		}
	}

	body := Scroll(items...).K(cfg.Key).St(St().H(cfg.Height))
	if cfg.Keyboard {
		// 焦点落在滚动容器上：↑↓←→ 移动活动单元格，Enter 编辑 / 触发行点击。
		body.St(St().FocusOn().NoFocusRing())
		body.OnKey = func(k uint32) { tableKeyNav(cfg, k) }
	}
	header.K(cfg.Key + "-hd")
	inner := Column(header, Divider().K(cfg.Key+"-hdiv"))
	if cfg.Loading || cfg.Count == 0 {
		if cfg.Loading {
			inner.Add(body)
		} else {
			text := cfg.EmptyText
			if text == "" {
				text = "暂无数据"
			}
			inner.Add(EmptyState("", text, "", "", nil).St(St().H(cfg.Height)))
		}
	} else {
		inner.Add(body)
	}
	if len(cfg.Footer) > 0 {
		var footNodes []*Node
		if cfg.Checkable {
			n := sel.count(cfg.Count)
			footNodes = append(footNodes, Text(fmt.Sprintf("已选 %d / %d", n, cfg.Count)).
				St(St().Text(11.5, 500, ColTextMuted)))
		}
		footNodes = append(footNodes, cfg.Footer...)
		foot := Row(footNodes...).St(St().GapOf(10).PadXY(14, 10).BgC(tableAlpha(ColText, 0.06)))
		inner.Add(Divider(), foot)
	}
	// 表头下拉面板浮在表体之上：叠进 Stack 用绝对定位，不参与竖向布局。
	// 旧做法把它当成一列内容插进来，面板有多长，下面的表体 / 页脚就被往下
	// 挤多少（点开列设置，整张表「弹」下去一截）。纵向位置取「表头下方分隔线
	// 的下沿」相对表头顶部的偏移（都是上一帧的窗口坐标，差值即本卡片内偏移），
	// 因此不用自己算表头高度，空表 / 加载中也照样能弹出。
	card := inner
	if panel := tablePanel[cfg.Key]; panel != "" {
		if hd, ok := LastFrameOf(cfg.Key + "-hd"); ok && hd.W > 0 {
			if dv, ok2 := LastFrameOf(cfg.Key + "-hdiv"); ok2 {
				card = Stack(inner, tableHeaderPanel(cfg, panel).St(
					St().W(hd.W).AbsTL(0, dv.Y-hd.Y+dv.H).Shadow(18, 8, 0, "rgba(0,0,0,0.40)")))
			}
		}
	}
	// 卡片：去掉描边，靠底色区分块；底色比页面亮一档（ColBgSoft），否则与页面
	// 背景几乎同色 —— 看不出「这是一块表格」，叠了主色也看不出来。
	selCount := 0
	if cfg.Checkable {
		selCount = sel.count(cfg.Count)
	}
	block := Column(Divider(), card).St(St().R(12).BgC(ColBgSoft).Clipped())
	if layer := tableBlockTint(selCount > 0, IsFocused(cfg.Key)); layer != nil {
		// Stack 先画的在下面：半透明主色层垫底，与行 / 表头的半透明底色自然混合，
		// 省掉自己做颜色混合。
		block = Stack(Box().St(St().AbsFill().R(12).BgC(layer).NoFocusRing()), block)
	}
	// Key 必须落在最终节点上（包了 Stack 之后），否则 LastFrameOf / 调试
	// 拿到的是里层节点的 frame。
	block.K(cfg.Key + "-card")
	return block
}

// tableBlockTint 表格整块底色：选中 / 聚焦两态叠加，未命中返回 nil（只留基础底色）。
func tableBlockTint(hasSel, focused bool) any {
	switch {
	case hasSel && focused:
		return tableAlpha(ColPrimary, 0.26)
	case focused:
		return tableAlpha(ColPrimary, 0.20)
	case hasSel:
		return tableAlpha(ColPrimary, 0.14)
	}
	return nil
}

// sortInts 小整数切片插入排序（表格行下标规模小，避免引入 sort 依赖开销）。
func sortInts(a []int) {
	for i := 1; i < len(a); i++ {
		v := a[i]
		j := i - 1
		for j >= 0 && a[j] > v {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = v
	}
}

// sortStrings 字符串插入排序（筛选项通常只有几十个）。
func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		v := a[i]
		j := i - 1
		for j >= 0 && a[j] > v {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = v
	}
}
