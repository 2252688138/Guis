<!-- group: 数据展示 -->
# 列表 / 表格 / 树 · ListRows / Table / TableV / VList / FileTree

## 1. ListRows 列表行

```go
ui.ListRows([]ui.ListRowItem{
    {Key: "a", Title: "设计稿.fig", Sub: "12.4 MB · 今天", Tag: "已同步", TagColor: ui.ColSuccess,
     Glyph: "✓", Color: ui.ColPrimary},
    {Key: "b", Title: "需求.docx", Sub: "3.1 MB · 昨天", Checked: true},
}, ui.ListRowsOptions{
    Key:      "files",
    Selected: "a",
    Dividers: true,     // 行间分隔线
    CheckBox: true,     // 显示多选框
    Compact:  true,     // 紧凑行（36 高）
    OnPick:   func(it ui.ListRowItem, i int) { sel = it.Key },
    OnCheck:  func(it ui.ListRowItem, i int, on bool) { toggle(it.Key, on) },
})
```

## 2. 简单表格 Table

```go
ui.Table(headers, widths, rows, onRow)
// headers: []string
// widths:  []float32（0 = 弹性列）
// rows:    [][]*ui.Node（每行单元格节点）
// onRow:   整行点击回调（可为 nil）
```

斑马纹、表头、固定/弹性列宽由组件处理。

## 3. 虚拟表格 TableV（大数据量首选）

```go
ui.TableV(ui.TableVConfig{
    Key:      "orders",
    Headers:  []string{"订单号", "客户", "金额", "状态"},
    Widths:   []float32{140, 0, 110, 90},   // 0 = 弹性列
    RowH:     34,
    Height:   420,
    Count:    len(orders),
    Row: func(i int) []*ui.Node {
        o := orders[i]
        return []*ui.Node{ui.Text(o.ID), ui.Text(o.Customer), ui.Text(o.Amount), statusTag(o)}
    },
    Groups: []ui.TableGroup{{Label: "本月", Start: 0, Count: 12}},  // 可折叠分组
    Footer: []*ui.Node{ui.Text("合计"), nil, ui.Text(total), nil},
    Resizable: true,                     // 表头分隔条拖拽调列宽（持久化到偏好）
    SortCol: sortCol, SortAsc: sortAsc,
    OnSort:  func(col int) { sortCol, sortAsc = cycle(col) },
    OnRow:   func(i int) { open(i) },
})
ui.TableColWidth("orders", 2)             // 读取拖拽后的列宽
ui.SetTableColWidth("orders", 2, 160)
```

只渲染可见行，几万行也不卡。

表格增强能力（多选 / 行状态 / 列筛选 / 列显隐 / 冻结列 / 单元格编辑 / 加载骨架 / 导出 / 分页）见第 10 节。

## 4. 虚拟列表 VList

```go
ui.VList("logs", len(lines), 24, 360, func(i int) *ui.Node {   // 定行高
    return ui.Text(lines[i])
})

ui.VListOpt("logs2", len(lines), func(i int) *ui.Node { return row(i) },
    ui.VListOptions{RowHeight: 26, Height: 400, Overscan: 6, Gap: 2, Empty: ui.Empty("暂无", "")})

ui.VListVar("mix", heights, 420, func(i int) *ui.Node { return block(i) })  // 变行高

first, last := ui.VListVisible(len(lines), ui.ScrollOffset("logs"), 360, 24, 4)
```

## 5. 拖拽重排 ReorderList

```go
ui.ReorderList(ui.ReorderListOptions{
    Key: "queue", Count: len(items), RowH: 40, Height: 360,
    Row:    func(i int) *ui.Node { return row(items[i]) },
    OnMove: func(from, to int) { items = ui.MoveSlice(items, from, to) },
})
```

固定行高、整行拖动，插入位置高亮，松手回调 `OnMove`。

## 6. 文件树 FileTree

```go
nodes := []ui.TreeNode{
    {Key: "ui", Label: "ui", Kind: ui.TreeFolder, Children: []ui.TreeNode{
        {Key: "ui/app.go", Label: "app.go", Kind: ui.TreeFile, Tag: "改", TagColor: ui.ColWarn},
        {Key: "ui/layout.go", Label: "layout.go", Kind: ui.TreeFile},
    }},
    {Key: "README.md", Label: "README.md", Kind: ui.TreeLink},
}
ui.FileTree(nodes, ui.TreeOptions{
    Key:      "files",
    Expanded: []string{"ui"},      // 仅首次构建生效，之后由点击记忆
    Selected: "ui/app.go",
    Indent:   16,
    RowH:     30,
    OnPick:   func(n ui.TreeNode) { open(n.Key) },
    OnOpen:   func(n ui.TreeNode) { openInEditor(n.Key) }, // 双击（400ms 内二次点击），当次不再触发 OnPick
    OnToggle: func(n ui.TreeNode, open bool) {},
})
ui.TreeSetAllOpen("files", nodes, true)   // 工具条：全部展开 / 收起
ui.TreeSetOpen("files", "ui", false)
ui.TreeSelected("files")
ui.TreeSetSelected("files", "README.md")
```

`Kind`：`TreeFolder / TreeFile / TreeLink`（决定图标）；`Tag` 是行右侧小标签（如「12」「已改」）。
折叠的子树**不构建节点**，所以上万节点的目录树也很轻。

## 7. 聊天列表

聊天行没有独立组件，用 `ListRows` + 气泡（`Stack` + 圆角 + 左右对齐）即可；
`gallery` 的 `case_chat.go` 是完整示例（头像、时间、左右气泡、输入条）。

## 8. 分页器

```go
ui.Pager(ui.PagerOptions{
    Key: "list", Page: page, Total: 9, Window: 2,   // 当前页左右各显示几页
    Locked: 6,                                       // 前 6 页之后上锁（锁标 + 不可点）
    OnPick: func(p int) { page = p },
})
```

注意：`Pager` 内部用 `Wrap` 排版并显式给了总宽；放进 `Row` 时不要再包一层会让它测量无限的容器。

## 9. 性能对照表

| 数据量 | 该用什么 |
| --- | --- |
| ≤ 200 行，行内容简单 | `Table` / `ListRows` |
| 上千行 | `TableV` / `VList` |
| 变行高长列表 | `VListVar` |
| 需要拖拽排序 | `ReorderList` |
| 目录树 | `FileTree`（折叠即不构建） |
| 卡片流 | `MediaCards`（`Wrap` 自动换行，见 41 章） |

## 10. 表格增强（TableV 新能力）

### 10.1 配置速查

```go
ui.TableV(ui.TableVConfig{
    Key: "orders", Headers: []string{"订单号", "客户", "金额", "状态"},
    Widths: []float32{110, 0, 120, 96},   // 0 = 弹性列
    RowH: 36, Height: 250, Count: len(rows),
    Row: func(i int) []*ui.Node { ... },

    // 多选：表头全选 / 半选，选中集合按 Key 由组件维护
    // 选中行样式：TableSelectTint（默认：淡主色底 + 左侧主色条）
    //             TableSelectBar（只画左侧条，保留行状态色 / 斑马纹）
    SelectStyle: ui.TableSelectTint,
    Checkable:  true,
    OnCheck:    func(i int, on bool) { ... },
    OnCheckAll: func(on bool) { ... },

    // 行选中（单选）——点击某行即把该行标成当前行：整行主色底 + 左侧主色条，
    // 与勾选框的多选互不影响。读：TableActiveRow；写：SetTableActiveRow。
    Selectable: true,
    OnRow:      func(i int) { ... },

    // 行状态：整行着色 + 左侧状态条（RowDisabled 额外灰化）
    RowState: func(i int) ui.RowState {
        switch rows[i].Status {
        case "已付款": return ui.RowNormal
        case "待确认": return ui.RowWarn
        default:      return ui.RowDanger
        }
    },

    // 列筛选：Filters[col] 非空时该列表头出现筛选按钮（胶囊多选面板）
    Filters:  [][]string{nil, nil, nil, {"已付款", "待确认", "已取消"}},
    OnFilter: func(col int) { page = 1 },   // 用 TableFilterValues 取勾选值重算数据

    // 列显隐：表头右侧 ⚙ 面板勾选
    ColMenu: true,

    // 冻结列 + 横向翻列：前 N 列始终可见，其余列用表头 ◀ ▶ 翻动
    FreezeCols: 1,

    // 单元格编辑：双击进入（编辑框自动贴合列宽 / 行高），回车提交；
    // 点击别处或 Tab 走人也会提交（失焦即提交），按 Esc 清焦点则取消、不写回。
    Editable:  true,
    CellValue: func(i, col int) string { ... },
    OnEdit:    func(i, col int, v string) { ... },
    ColAlign:  []ui.Align{ui.AlignStart, ui.AlignStart, ui.AlignEnd, ui.AlignStart},  // 列级对齐

    // 键盘导航：点单元格 / 行后 ↑↓ 换行、←→ 换列（只走可见列）、Enter 编辑或触发行点击
    Keyboard: true,

    // 空态 / 加载骨架
    EmptyText: "没有符合条件的订单",
    Loading:   loading, SkeletonRows: 8,

    // 导出数据源（TableExportCSV / TableCopyTSV 用）
    Export: func() ([]string, [][]string) { ... },
})
```

行状态取值：`ui.RowNormal` / `ui.RowOk` / `ui.RowWarn` / `ui.RowDanger` / `ui.RowDisabled`。
颜色优先级：选中 > 悬停 > 行状态 > 斑马纹。选中行左侧固定一条主色竖条，行状态
另有一条强调色竖条（两条并列，选中在前），所以「已取消 + 已勾选」这类叠加态仍能
一眼分辨；选中行再悬停会加深一档主色底。所有着色都取自主题色（`ColPrimary` /
`ColSuccess` …），切主题自动跟随。

### 10.2 状态读写

```go
ui.TableSelectedRows("orders")          // 选中行下标（升序）
ui.TableSelectedIndices("orders", n)    // 具体选中下标（全选态自动展开，批量操作用它）
ui.TableSelectedCount("orders", n)      // 选中行数（全选态换算）
ui.SetTableSelectedRows("orders", []int{1, 3})
ui.ClearTableSelection("orders")

ui.TableActiveRow("orders")            // 当前选中行（Selectable 点击 / 键盘移动的那一行）
ui.SetTableActiveRow("orders", 2)       // 设成当前行（-1 清除），整行换主色底 + 左侧主色条

ui.TableFilterValues("orders", 3)       // 某列已勾选的筛选项
ui.SetTableFilterValues("orders", 3, []string{"待确认"})

ui.TableColumnHidden("orders", 2)       // 列是否隐藏
ui.SetTableColumnHidden("orders", 2, true)

ui.TableColOffset("orders")             // 冻结列之后翻过的列数
ui.SetTableColOffset("orders", 0)

ui.TableStartEdit("orders", 0, 2)       // 进入编辑态
ui.TableEditing("orders")               // (row, col, ok)
ui.TableStopEdit("orders")

ui.TableFocusCell("orders")             // 键盘活动单元格 (row, col, ok)
ui.SetTableFocusCell("orders", 3, 1)    // 设置活动单元格并拿到键盘焦点

ui.TableResetState("orders")            // 换数据源时清空全部增强状态
```

### 10.3 导出 / 复制

```go
err := ui.TableExportCSV("orders", "orders.csv")  // UTF-8 BOM + CRLF，Excel 直接可读
ok  := ui.TableCopyTSV("orders")                  // 表头 + 全部行，粘进 Excel / WPS
```

两者都依赖建表时登记的 `Export` 回调，没登记会返回错误 / false。

### 10.3.1 外观

表格块**不画描边**，靠卡片底色（`ColBgSoft`）与页面区分；表头 / 页脚 / 斑马纹都是半透明叠加，
所以整块底色变化能透出来：

| 状态 | 整块叠加（在 ColBgSoft 上） |
| --- | --- |
| 常态 | 无 |
| 勾选了行 | 主色 14% |
| 表格持有键盘焦点（点过表格 / 方向键进入） | 主色 20% |
| 选中 + 聚焦 | 主色 26%（最深） |

行级样式（优先级从上到下）：

| 行状态 | 底色 | 左侧竖条 |
| --- | --- | --- |
| 当前选中行（`Selectable`：点击行 / 键盘移动） | 主色 16%（悬停 22%） | 3px 主色 |
| 勾选行（`Checkable`） | 主色 16%（悬停 24%）；`TableSelectBar` 时不铺底 | 3px 主色 |
| 行状态 成功 / 警告 / 危险 / 禁用 | 对应色 10% / 13% / 13% / 8% | 3px 状态色 |
| 悬停 | `ColBgSoft` | — |
| 斑马纹 / 常态 | 文字色 3% / 透明 | — |

> 旧版会在活动单元格上画 2px 主色描边，看起来像「表格的边框」，已去掉 —— 当前行现在
> 由整行变色表示。

### 10.4 分页器 TablePager

```go
ui.TablePager(ui.TablePagerOptions{
    Key: "orders", Page: page, PageSize: size, Total: len(rows),
    Sizes: []int{5, 10, 20},                 // 点「N 条/页」切到下一档并回到第 1 页
    OnChange: func(p, s int) { page, size = p, s },
})
```

页数按 `Total / PageSize` 换算、页码越界自动夹紧，内部复用数字分页器 `Pager`。
