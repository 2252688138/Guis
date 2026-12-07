package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestTableVCheckableAndSelection 多选：表头全选 + 单行切换 + 辅助函数。
func TestTableVCheckableAndSelection(t *testing.T) {
	key := "pro-check"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"#", "名称"}, Widths: []float32{80, 0},
		RowH: 30, Height: 200, Count: 20, Checkable: true,
		Row: func(i int) []*Node { return []*Node{Text(itox(i)), Text("x")} },
	}
	root := TableV(cfg)
	body := findKey(root, key)
	if body == nil {
		t.Fatal("找不到表格滚动容器")
	}
	// 首行应是数据行，且带勾选框（比非多选时多一个子节点）。
	row := findKey(root, key+"-r-0")
	if row == nil {
		t.Fatal("找不到第 0 行")
	}
	if len(row.Children) != 3 {
		t.Fatalf("多选行应有 勾选 + 2 列，实际 %d", len(row.Children))
	}

	SetTableSelectedRows(key, []int{2, 5})
	if n := TableSelectedCount(key, 20); n != 2 {
		t.Fatalf("选中数应为 2，实际 %d", n)
	}
	got := TableSelectedRows(key)
	if len(got) != 2 || got[0] != 2 || got[1] != 5 {
		t.Fatalf("选中行返回错误：%v", got)
	}
	ClearTableSelection(key)
	if n := TableSelectedCount(key, 20); n != 0 {
		t.Fatalf("清空后应为 0，实际 %d", n)
	}

	// 全选态：set 存的是反选行，TableSelectedIndices 按 total 展开。
	s := tableSelFor(key)
	s.all = true
	s.set = map[int]bool{1: true}
	idx := TableSelectedIndices(key, 5)
	if len(idx) != 4 || idx[0] != 0 || idx[1] != 2 || idx[3] != 4 {
		t.Fatalf("全选态展开错误：%v", idx)
	}
	if n := TableSelectedCount(key, 5); n != 4 {
		t.Fatalf("全选态计数应为 4，实际 %d", n)
	}
	ClearTableSelection(key)
}

// TestTableVHiddenColumnAndFreeze 列显隐 + 冻结列翻列起点夹紧。
func TestTableVHiddenColumnAndFreeze(t *testing.T) {
	key := "pro-cols"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A", "B", "C"}, Widths: []float32{80, 80, 80},
		RowH: 30, Height: 120, Count: 3, FreezeCols: 1,
		Row: func(i int) []*Node { return []*Node{Text("a"), Text("b"), Text("c")} },
	}
	TableV(cfg)
	row := findKey(TableV(cfg), key+"-r-0")
	if row == nil {
		t.Fatal("找不到第 0 行")
	}
	full := len(row.Children)

	SetTableColumnHidden(key, 2, true)
	row = findKey(TableV(cfg), key+"-r-0")
	if row == nil {
		t.Fatal("隐藏列后找不到第 0 行")
	}
	if len(row.Children) != full-1 {
		t.Fatalf("隐藏一列后应少一个单元格：%d → %d", full, len(row.Children))
	}
	SetTableColumnHidden(key, 2, false)

	SetTableColOffset(key, 99)
	TableV(cfg)
	if off := TableColOffset(key); off != 1 {
		t.Fatalf("翻列起点应夹紧到 1（2 列可翻），实际 %d", off)
	}
}

// TestTableVLoadingAndEmpty 加载骨架与空态。
func TestTableVLoadingAndEmpty(t *testing.T) {
	key := "pro-load"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A"}, Widths: []float32{0},
		RowH: 30, Height: 120, Count: 50, Loading: true, SkeletonRows: 3,
		Row: func(i int) []*Node { return []*Node{Text("x")} },
	}
	body := findKey(TableV(cfg), key)
	if body == nil {
		t.Fatal("加载态应有滚动容器")
	}
	if len(body.Children) != 3 {
		t.Fatalf("骨架行应为 3，实际 %d", len(body.Children))
	}

	cfg.Loading = false
	cfg.Count = 0
	cfg.EmptyText = "空的"
	if body := findKey(TableV(cfg), key); body != nil {
		t.Fatal("空数据时不应渲染滚动容器")
	}
}

// TestTableVRowState 行状态着色不应影响结构。
func TestTableVRowState(t *testing.T) {
	key := "pro-state"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A", "B"}, Widths: []float32{60, 60},
		RowH: 30, Height: 120, Count: 4,
		RowState: func(i int) RowState { return RowState(i % 4) },
		Row:      func(i int) []*Node { return []*Node{Text("a"), Text("b")} },
	}
	root := TableV(cfg)
	if findKey(root, key+"-r-0") == nil || findKey(root, key+"-r-2") == nil {
		t.Fatal("状态行渲染缺失")
	}
}

// TestTablePagerClamp 分页器页码夹紧与页数换算。
func TestTablePagerClamp(t *testing.T) {
	var gotPage, gotSize int
	n := TablePager(TablePagerOptions{
		Key: "pro-pager", Page: 99, PageSize: 10, Total: 25,
		OnChange: func(p, s int) { gotPage, gotSize = p, s },
	})
	if n == nil {
		t.Fatal("分页器为空")
	}
	// 25 条 / 每页 10 = 3 页；越界页应被夹到 3（当前页按钮高亮，不在回调里改）
	if findKey(n, "pager:pro-pager-pages:1") == nil {
		t.Fatal("缺少第 1 页按钮")
	}
	btn := findKey(n, "pager:pro-pager-pages:1")
	btn.OnClick()
	if gotPage != 1 || gotSize != 10 {
		t.Fatalf("回调参数错误：page=%d size=%d", gotPage, gotSize)
	}
	sizeBtn := findKey(n, "pro-pager-size")
	sizeBtn.OnClick()
	if gotSize != 20 || gotPage != 1 {
		t.Fatalf("切换每页条数错误：page=%d size=%d", gotPage, gotSize)
	}
}

// TestTableExport 导出 CSV 与 TSV 数据来源。
func TestTableExport(t *testing.T) {
	key := "pro-export"
	TableResetState(key)
	TableV(TableVConfig{
		Key: key, Headers: []string{"A"}, Widths: []float32{0},
		RowH: 24, Height: 80, Count: 1,
		Row: func(i int) []*Node { return []*Node{Text("x")} },
		Export: func() ([]string, [][]string) {
			return []string{"编号", "名称"}, [][]string{{"1", "甲"}, {"2", "乙"}}
		},
	})
	if _, rows, ok := TableExportData(key); !ok || len(rows) != 2 {
		t.Fatalf("导出数据缺失：ok=%v rows=%d", ok, len(rows))
	}
	path := filepath.Join(t.TempDir(), "out.csv")
	if err := TableExportCSV(key, path); err != nil {
		t.Fatalf("导出失败：%v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if len(s) < 3 || s[:3] != "\ufeff" {
		t.Fatal("CSV 缺少 UTF-8 BOM")
	}
	if !containsAll(s, "编号", "甲", "乙") {
		t.Fatalf("CSV 内容不完整：%q", s)
	}
}

// TestTableFilterValues 列筛选值读写。
func TestTableFilterValues(t *testing.T) {
	key := "pro-filter"
	TableResetState(key)
	TableV(TableVConfig{
		Key: key, Headers: []string{"状态"}, Widths: []float32{0},
		RowH: 24, Height: 80, Count: 1,
		Filters: [][]string{{"已付款", "待确认"}},
		Row:     func(i int) []*Node { return []*Node{Text("已付款")} },
	})
	SetTableFilterValues(key, 0, []string{"待确认"})
	got := TableFilterValues(key, 0)
	if len(got) != 1 || got[0] != "待确认" {
		t.Fatalf("筛选项读取错误：%v", got)
	}
	SetTableFilterValues(key, 0, nil)
	if got := TableFilterValues(key, 0); len(got) != 0 {
		t.Fatalf("清空筛选失败：%v", got)
	}
}

// TestTableVKeyboardNav 键盘导航：↑↓←→ 移动活动单元格并跟随滚动。
func TestTableVKeyboardNav(t *testing.T) {
	a := testApp()
	currentApp.Store(a)
	defer currentApp.Store(nil)

	key := "pro-keys"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A", "B", "C"}, Widths: []float32{60, 60, 60},
		RowH: 30, Height: 90, Count: 20, Keyboard: true,
		Row:   func(i int) []*Node { return []*Node{Text("a"), Text("b"), Text("c")} },
		OnRow: func(int) {},
	}
	body := findKey(TableV(cfg), key)
	if body == nil {
		t.Fatal("找不到表格滚动容器")
	}
	if body.OnKey == nil || !body.Style.Focusable {
		t.Fatal("Keyboard 开启后滚动容器应可聚焦并挂 OnKey")
	}

	SetTableFocusCell(key, 0, 0)
	body.OnKey(VK_DOWN)
	if r, c, ok := TableFocusCell(key); !ok || r != 1 || c != 0 {
		t.Fatalf("↓ 后应为 (1,0)，实际 (%d,%d)", r, c)
	}
	body.OnKey(VK_RIGHT)
	body.OnKey(VK_RIGHT)
	if _, c, _ := TableFocusCell(key); c != 2 {
		t.Fatalf("→→ 后列应为 2，实际 %d", c)
	}
	body.OnKey(VK_RIGHT) // 已在最后一列，应夹住
	if _, c, _ := TableFocusCell(key); c != 2 {
		t.Fatalf("越界列应夹住，实际 %d", c)
	}
	body.OnKey(VK_LEFT)
	if _, c, _ := TableFocusCell(key); c != 1 {
		t.Fatalf("← 后列应为 1，实际 %d", c)
	}

	// 上边界夹紧。
	SetTableFocusCell(key, 0, 0)
	body.OnKey(VK_UP)
	if r, _, _ := TableFocusCell(key); r != 0 {
		t.Fatalf("首行再 ↑ 应夹住 0，实际 %d", r)
	}

	// 下移到最后一行：应夹住并在需要时滚动。
	SetTableFocusCell(key, 0, 0)
	for i := 0; i < 40; i++ {
		body.OnKey(VK_DOWN)
	}
	if r, _, _ := TableFocusCell(key); r != 19 {
		t.Fatalf("末行应夹住 19，实际 %d", r)
	}
	if off := ScrollOffset(key); off <= 0 {
		t.Fatalf("键盘移动后应滚动跟随，offset=%v", off)
	}

	// Enter 进入编辑（Editable + OnEdit 时）。
	editKey := "pro-keys-edit"
	TableResetState(editKey)
	ecfg := TableVConfig{
		Key: editKey, Headers: []string{"A", "B"}, Widths: []float32{60, 60},
		RowH: 30, Height: 90, Count: 5, Keyboard: true, Editable: true,
		Row:       func(i int) []*Node { return []*Node{Text("a"), Text("b")} },
		CellValue: func(i, c int) string { return "1" },
		OnEdit:    func(i, c int, v string) {},
	}
	ebody := findKey(TableV(ecfg), editKey)
	if ebody == nil || ebody.OnKey == nil {
		t.Fatal("编辑表格缺少键盘钩子")
	}
	SetTableFocusCell(editKey, 2, 1)
	ebody.OnKey(VK_RETURN)
	if r, c, ok := TableEditing(editKey); !ok || r != 2 || c != 1 {
		t.Fatalf("回车应进入 (2,1) 编辑态，实际 (%d,%d) ok=%v", r, c, ok)
	}
}

// TestTableVSelectStyle 选中行 = 内容 + 左侧主色条（有行状态时再加状态条）。
func TestTableVSelectStyle(t *testing.T) {
	key := "pro-sel-style"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A"}, Widths: []float32{80},
		RowH: 30, Height: 120, Count: 5, Checkable: true,
		RowState: func(i int) RowState { return RowWarn },
		Row:      func(i int) []*Node { return []*Node{Text("a")} },
	}
	SetTableSelectedRows(key, []int{1})
	root := TableV(cfg)

	row := findKey(root, key+"-r-1")
	if row == nil {
		t.Fatal("找不到选中行")
	}
	if row.Kind != KStack {
		t.Fatalf("选中行外层应为 Stack，实际 Kind=%v", row.Kind)
	}
	if len(row.Children) != 3 {
		t.Fatalf("选中 + 行状态应有「内容 + 选中条 + 状态条」3 个子节点，实际 %d", len(row.Children))
	}

	row0 := findKey(root, key+"-r-0")
	if row0 == nil || row0.Kind != KStack || len(row0.Children) != 2 {
		t.Fatalf("未选中的状态行应只有「内容 + 状态条」，实际 Kind=%v 子节点=%d", row0.Kind, len(row0.Children))
	}
}

// TestTableVSelectBarLayout 竖条必须贴在行左边缘、与行同高（防止被裁到表格外）。
func TestTableVSelectBarLayout(t *testing.T) {
	key := "pro-bar"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A", "B"}, Widths: []float32{80, 0},
		RowH: 30, Height: 200, Count: 5, Checkable: true,
		RowState: func(i int) RowState { return RowWarn },
		Row:      func(i int) []*Node { return []*Node{Text("a"), Text("b")} },
	}
	SetTableSelectedRows(key, []int{1})
	root := Column(TableV(cfg)).St(St().Padding(10))
	LayoutForTest(root, 800, 600, "Microsoft YaHei UI", 1)

	row := findKey(root, key+"-r-1")
	if row == nil {
		t.Fatal("找不到选中行")
	}
	if row.Kind != KStack || len(row.Children) != 3 {
		t.Fatalf("选中 + 状态行应为 Stack 且 3 个子节点，实际 Kind=%v children=%d", row.Kind, len(row.Children))
	}
	selBar, stateBar := row.Children[1], row.Children[2]
	t.Logf("row=%+v sel=%+v state=%+v", row.Frame, selBar.Frame, stateBar.Frame)
	if selBar.Frame.W != 3 || stateBar.Frame.W != 3 {
		t.Fatalf("竖条宽度应为 3，实际 %v / %v", selBar.Frame.W, stateBar.Frame.W)
	}
	if selBar.Frame.X != row.Frame.X {
		t.Fatalf("选中条应贴在行左边缘：bar.x=%v row.x=%v", selBar.Frame.X, row.Frame.X)
	}
	if stateBar.Frame.X != row.Frame.X+3 {
		t.Fatalf("状态条应紧跟选中条：bar.x=%v row.x=%v", stateBar.Frame.X, row.Frame.X)
	}
	if selBar.Frame.H != row.Frame.H {
		t.Fatalf("竖条应与行同高：bar.h=%v row.h=%v", selBar.Frame.H, row.Frame.H)
	}
}

// TestTableRowTintStyle 选中底色：Tint 模式用主色叠加，Bar 模式回落原底色；
// 选中态再悬停要更深一档。
func TestTableRowTintStyle(t *testing.T) {
	tint := C(tableRowTint(0, RowNormal, true, false, false, TableSelectTint))
	bar := C(tableRowTint(0, RowNormal, true, false, false, TableSelectBar))
	if tint == bar {
		t.Fatalf("Tint 与 Bar 的选中底色不应相同：%v", tint)
	}
	if bar.A != 0 {
		t.Fatalf("Bar 模式应回落透明行底（交由卡片底色/斑马纹），实际 %v", bar)
	}
	hover := C(tableRowTint(0, RowNormal, true, false, true, TableSelectTint))
	if hover.A <= tint.A {
		t.Fatalf("选中行悬停应更深：hover.A=%v tint.A=%v", hover.A, tint.A)
	}
	// 未选中时行状态色优先于斑马纹。
	warn := C(tableRowTint(0, RowWarn, false, false, false, TableSelectTint))
	if warn == C(ColRow) || warn == C(ColRowAlt) {
		t.Fatalf("警告行应使用状态色，实际 %v", warn)
	}
}

// TestTableHeaderAlignsWithRows 表头列必须与数据列严格对齐（弹性列不能被挤压）。
func TestTableHeaderAlignsWithRows(t *testing.T) {
	key := "pro-align"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A", "B", "C", "D"},
		Widths:     []float32{120, 0, 100, 140},
		RowH:       30,
		Height:     200,
		Count:      5,
		Checkable:  true,
		Resizable:  true,
		ColMenu:    true,
		FreezeCols: 1,
		Filters:    [][]string{nil, nil, {"x", "y"}, nil},
		Row: func(i int) []*Node {
			return []*Node{Text("a"), Text("b"), Text("c"), Text("d")}
		},
	}
	root := Column(TableV(cfg)).St(St().Padding(10))
	LayoutForTest(root, 900, 600, "Microsoft YaHei UI", 1)

	hd := findKey(root, key+"-hd")
	if hd == nil {
		t.Fatal("找不到表头")
	}
	// 表头右侧工具（翻列 / 列显隐）是绝对定位覆盖层，外面多包了一层 Stack。
	headRow := hd
	if hd.Kind == KStack && len(hd.Children) > 0 {
		headRow = hd.Children[0]
	}
	// 第一格是勾选框，后面才是列。
	if len(headRow.Children) != len(cfg.Headers)+1 {
		t.Fatalf("表头子节点数应为 勾选 + %d 列，实际 %d", len(cfg.Headers), len(headRow.Children))
	}
	for i := range cfg.Headers {
		head := headRow.Children[1+i]
		data := findKey(root, fmt.Sprintf("%s-c-0-%d", key, i))
		if data == nil {
			t.Fatalf("找不到数据单元格 %d", i)
		}
		if head.Frame.X != data.Frame.X || head.Frame.W != data.Frame.W {
			t.Fatalf("第 %d 列错位：表头 x=%.0f w=%.0f，数据 x=%.0f w=%.0f",
				i, head.Frame.X, head.Frame.W, data.Frame.X, data.Frame.W)
		}
	}
}

// TestTableVEditDoubleClick 双击进入编辑 → 输入框必须拿到焦点、能接收字符并提交。
func TestTableVEditDoubleClick(t *testing.T) {
	a := testApp()
	currentApp.Store(a)
	defer currentApp.Store(nil)

	key := "pro-edit"
	TableResetState(key)
	edited := ""
	cfg := TableVConfig{
		Key: key, Headers: []string{"A", "B"}, Widths: []float32{80, 80},
		RowH: 30, Height: 120, Count: 3, Editable: true, Keyboard: true,
		Row:       func(i int) []*Node { return []*Node{Text("a"), Text("b")} },
		CellValue: func(i, c int) string { return "10" },
		OnEdit:    func(i, c int, v string) { edited = v },
	}
	build := func() {
		a.root = Column(TableV(cfg))
		LayoutForTest(a.root, 600, 400, "Microsoft YaHei UI", 1)
	}

	// 双击：连续两次点同一个单元格。
	build()
	if c := findKey(a.root, key+"-c-0-1"); c == nil || c.OnClick == nil {
		t.Fatal("单元格没有点击回调")
	} else {
		c.OnClick()
	}
	build()
	if c := findKey(a.root, key+"-c-0-1"); c == nil || c.OnClick == nil {
		t.Fatal("单元格没有点击回调")
	} else {
		c.OnClick()
	}
	if _, col, ok := TableEditing(key); !ok || col != 1 {
		t.Fatalf("双击应进入 (0,1) 编辑态，实际 ok=%v col=%d", ok, col)
	}
	if got, want := FocusedKey(), fmt.Sprintf("%s-e-0-1", key); got != want {
		t.Fatalf("编辑态焦点应在输入框：got=%q want=%q", got, want)
	}

	// 渲染编辑态 → 输入框节点应能接收字符。
	build()
	in := findKey(a.root, fmt.Sprintf("%s-e-0-1", key))
	if in == nil {
		t.Fatal("编辑态找不到输入框节点")
	}
	if in.OnChar == nil {
		t.Fatal("输入框节点没有 OnChar，无法输入")
	}
	// 编辑框必须落在单元格内（高度不顶破行、宽度不溢出列）。
	t.Logf("输入框 frame=%+v kind=%v styleW=%v grow=%v 列宽=80 行高=30",
		in.Frame, in.Kind, in.Style.Width, in.Style.Grow)
	if in.Frame.H > 30 {
		t.Fatalf("编辑框高度 %v 超过行高 30，会顶破行", in.Frame.H)
	}
	if in.Frame.W > 82 {
		t.Fatalf("编辑框宽度 %v 超过列宽 80，会溢出到相邻列", in.Frame.W)
	}
	// 走 app 的真实字符分发（focusedNode → OnChar），验证焦点确实落在输入框上。
	a.handleEvent(Event{Type: EvChar, Char: '4'})
	a.handleEvent(Event{Type: EvChar, Char: '2'})
	build()
	if v := tableEditVal[fmt.Sprintf("%s-e-0-1", key)]; v != "1042" {
		t.Fatalf("输入未累积到编辑值：%q", v)
	}
	if in2 := findKey(a.root, fmt.Sprintf("%s-e-0-1", key)); in2 != nil && in2.OnKey != nil {
		in2.OnKey(VK_RETURN)
	} else {
		t.Fatal("输入框没有 OnKey，回车无法提交")
	}
	if edited != "1042" {
		t.Fatalf("提交值不对：%q", edited)
	}
	if _, _, ok := TableEditing(key); ok {
		t.Fatal("提交后应退出编辑态")
	}
}

// TestTableVEditEscCancels Esc（清空焦点）应取消编辑、不写回数据。
func TestTableVEditEscCancels(t *testing.T) {
	a := testApp()
	currentApp.Store(a)
	defer currentApp.Store(nil)

	key := "pro-edit-esc"
	TableResetState(key)
	edited := ""
	cfg := TableVConfig{
		Key: key, Headers: []string{"A"}, Widths: []float32{80},
		RowH: 30, Height: 120, Count: 3, Editable: true,
		Row:       func(i int) []*Node { return []*Node{Text("a")} },
		CellValue: func(i, c int) string { return "10" },
		OnEdit:    func(i, c int, v string) { edited = v },
	}
	build := func() {
		a.root = Column(TableV(cfg))
		LayoutForTest(a.root, 600, 400, "Microsoft YaHei UI", 1)
	}
	TableStartEdit(key, 1, 0)
	build() // 首帧：放行 tableEditPend
	if _, _, ok := TableEditing(key); !ok {
		t.Fatal("应处于编辑态")
	}
	SetFocus("") // 模拟 Esc
	build()      // 这一帧应判定为「焦点被清空 = 取消」
	if _, _, ok := TableEditing(key); ok {
		t.Fatal("Esc 后应退出编辑态")
	}
	if edited != "" {
		t.Fatalf("Esc 不应写回数据，实际写回 %q", edited)
	}
	if v, has := tableEditVal[fmt.Sprintf("%s-e-1-0", key)]; has && v != "" {
		t.Fatalf("取消后应清掉编辑值，实际 %q", v)
	}
}

// TestTableBlockTint 表格整块：无描边；有选中行 / 获得焦点时叠主色淡底（两态叠加）。
func TestTableBlockTint(t *testing.T) {
	a := testApp()
	currentApp.Store(a)
	defer currentApp.Store(nil)

	key := "pro-block"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A"}, Widths: []float32{80},
		RowH: 30, Height: 120, Count: 5, Checkable: true,
		Row: func(i int) []*Node { return []*Node{Text("a")} },
	}
	build := func() *Node {
		a.root = Column(TableV(cfg)).St(St().Padding(10))
		LayoutForTest(a.root, 400, 300, "Microsoft YaHei UI", 1)
		return findKey(a.root, key+"-card")
	}
	layerPaint := func(block *Node) (any, bool) {
		if block == nil || block.Kind != KStack || len(block.Children) == 0 {
			return nil, false
		}
		return block.Children[0].Style.Bg, true
	}

	// 常态：无描边、无主色叠加层。
	block := build()
	if block == nil {
		t.Fatal("找不到表格卡片")
	}
	if block.Style.Border != 0 {
		t.Fatalf("表格块不应有描边，实际 StrokeW=%v", block.Style.Border)
	}
	if _, has := layerPaint(block); has {
		t.Fatal("未选中也未聚焦时不应有主色叠加层")
	}

	// 有选中行。
	SetTableSelectedRows(key, []int{0})
	if p, has := layerPaint(build()); !has || C(p) != C(tableBlockTint(true, false)) {
		t.Fatalf("选中行时应有淡主色层，实际 %v", p)
	}

	// 获得焦点。
	SetTableSelectedRows(key, nil)
	SetFocus(key)
	if p, has := layerPaint(build()); !has || C(p) != C(tableBlockTint(false, true)) {
		t.Fatalf("聚焦时应有主色层，实际 %v", p)
	}

	// 两态叠加更深。
	SetTableSelectedRows(key, []int{1})
	p, has := layerPaint(build())
	if !has || C(p) != C(tableBlockTint(true, true)) {
		t.Fatalf("选中 + 聚焦应最深的层，实际 %v", p)
	}
	if C(p).A <= C(tableBlockTint(false, true)).A {
		t.Fatal("选中 + 聚焦应比只聚焦更深")
	}
	SetFocus("")
}

// TestTableActiveRowSelect 点击某行 → 该行整行换主色底（Selectable），其它行不受影响。
func TestTableActiveRowSelect(t *testing.T) {
	a := testApp()
	currentApp.Store(a)
	defer currentApp.Store(nil)

	key := "pro-active"
	TableResetState(key)
	cfg := TableVConfig{
		Key: key, Headers: []string{"A"}, Widths: []float32{80},
		RowH: 30, Height: 150, Count: 4, Selectable: true,
		Row: func(i int) []*Node { return []*Node{Text("a")} },
	}
	build := func() {
		a.root = Column(TableV(cfg))
		LayoutForTest(a.root, 600, 400, "Microsoft YaHei UI", 1)
	}
	rowBg := func(i int) (any, bool) {
		n := findKey(a.root, fmt.Sprintf("%s-r-%d", key, i))
		if n == nil {
			return nil, false
		}
		inner := n
		// 有竖条时行被包成 Stack，底色在内层 Row 上。
		if n.Kind == KStack && len(n.Children) > 0 {
			inner = n.Children[0]
		}
		return inner.Style.Bg, true
	}

	build()
	if TableActiveRow(key) != -1 {
		t.Fatalf("初始不应有选中行，实际 %d", TableActiveRow(key))
	}
	row := findKey(a.root, key+"-r-2")
	if row == nil || row.OnClick == nil {
		t.Fatal("行节点没有点击回调")
	}
	row.OnClick()
	if got := TableActiveRow(key); got != 2 {
		t.Fatalf("点击第 2 行后选中行应为 2，实际 %d", got)
	}
	build()
	if bg, _ := rowBg(2); C(bg).A == 0 {
		t.Fatalf("选中行应有主色底，实际 %v", bg)
	}
	if bg, _ := rowBg(0); C(bg).A != 0 {
		t.Fatalf("未选中行不应铺主色底，实际 %v", bg)
	}
	// 切到另一行：旧的恢复、新的变色。
	if n := findKey(a.root, key+"-r-1"); n != nil && n.OnClick != nil {
		n.OnClick()
	}
	if got := TableActiveRow(key); got != 1 {
		t.Fatalf("再点第 1 行应切换选中，实际 %d", got)
	}
	build()
	if bg, _ := rowBg(2); C(bg).A != 0 {
		t.Fatalf("切换后旧行应恢复常态，实际 %v", bg)
	}
	ClearTableSelection(key)
	if TableActiveRow(key) != -1 {
		t.Fatal("ClearTableSelection 应同时清掉当前选中行")
	}
}

// itox 测试用行号文本。
func itox(i int) string {
	if i == 0 {
		return "0"
	}
	buf := make([]byte, 0, 8)
	for i > 0 {
		buf = append([]byte{byte('0' + i%10)}, buf...)
		i /= 10
	}
	return string(buf)
}

// containsAll 子串全含判定。
func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		found := false
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
