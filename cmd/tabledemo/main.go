// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

// tabledemo —— ui.TableV 完整示例。
//
//	go run ./cmd/tabledemo
//
// 覆盖：搜索 / 表头排序 / 列筛选 / 列显隐 / 冻结首列翻列 / 多选与批量操作 /
// 单元格双击编辑 / 分页器 / 导出 CSV 与复制 TSV / 空态与加载骨架 / 行状态着色。
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/2252688138/Guis/ui"
)

// ---- 表格列下标（排序、对齐、编辑都按它取） ----

const (
	colID = iota
	colClient
	colCity
	colAmount
	colStatus
	colCreated
	colCount
)

// 订单状态全集（同时用作「状态」列的筛选项）。
var orderStatus = []string{"已付款", "待确认", "已取消", "已退款"}

var (
	demoClients = []string{"星河科技", "云图设计", "极慧软件", "南风传媒", "白鹭数据",
		"青柠电商", "木星智造", "桃源物流", "流云教育", "海石医疗"}
	demoCities = []string{"杭州", "上海", "深圳", "成都", "北京", "南京", "武汉", "西安"}
)

// order 一行订单。
type order struct {
	ID      string
	Client  string
	City    string
	Amount  float64
	Status  string
	Created string
}

// ---- 页面状态（UI 线程独占；loading 会被定时器改，用原子量） ----

const tableKey = "demo-orders"

var (
	orders []*order

	page    = 1
	size    = 10
	sortCol = -1
	sortAsc = true
	search  string
	tip     = "点单元格后可用 ↑↓←→ 切换单元格，回车进入编辑；点表头排序"

	loading atomic.Bool

	// selectStyle 选中行样式（Tint：淡主色底 + 左侧条；Bar：仅左侧条）。
	selectStyle = ui.TableSelectTint

	// scope 记住影响行集合的条件，条件一变就清空选中，避免下标错位。
	scope string

	// presetSel 启动预选行数（-select N 调试用，在 scope 清空之后应用）。
	presetSel int
	// presetActive 启动时的当前选中行（-active N 调试用）。
	presetActive int
)

func main() {
	pngPath := flag.String("png", "", "把首帧渲染成 PNG 后退出（离屏渲染，不开窗口，方便看效果 / 做回归）")
	pngW := flag.Int("w", 1100, "离屏渲染宽度")
	pngH := flag.Int("h", 780, "离屏渲染高度")
	dumpPath := flag.String("dump", "", "首帧后把布局树写入该文件并退出（排查布局 / 取值坐标）")
	selRows := flag.Int("select", 0, "启动时预选前 N 行（看「整块选中底色」效果的调试参数）")
	activeRow := flag.Int("active", -1, "启动时把第 N 行标为当前选中行（看行选中底色，调试参数）")
	flag.Parse()

	orders = makeOrders(83)
	if *selRows > 10 {
		*selRows = 10
	}
	presetSel = *selRows
	presetActive = *activeRow

	if *pngPath != "" {
		if err := ui.RenderToPNG(*pngPath, *pngW, *pngH, view); err != nil {
			fmt.Fprintln(os.Stderr, "渲染失败：", err)
			os.Exit(1)
		}
		fmt.Println("已写入", *pngPath)
		return
	}

	ui.SetEntry(func() (ui.Options, func() *ui.Node) {
		return ui.Options{
			Title:      "表格示例 · TableV",
			Width:      1100,
			Height:     780,
			Background: "#0b1220",
			DumpLayout: *dumpPath,
		}, view
	})
	ui.Main()
}

// makeOrders 造 n 条演示数据。
func makeOrders(n int) []*order {
	out := make([]*order, n)
	for i := range out {
		out[i] = &order{
			ID:      fmt.Sprintf("A%04d", 1000+i),
			Client:  demoClients[i%len(demoClients)],
			City:    demoCities[i%len(demoCities)],
			Amount:  float64(1280+i*137%9000) + float64(i%100)/100,
			Status:  orderStatus[i%len(orderStatus)],
			Created: time.Date(2026, 12, 1+i%18, 8+i%10, i*7%60, 0, 0, time.UTC).Format("01-02 15:04"),
		}
	}
	return out
}

// ---- 数据加工 ----

// rows 搜索 + 状态筛选 + 排序后的全部行。
func rows() []*order {
	q := strings.ToLower(strings.TrimSpace(search))
	picked := ui.TableFilterValues(tableKey, colStatus)
	out := make([]*order, 0, len(orders))
	for _, o := range orders {
		if q != "" && !(strings.Contains(strings.ToLower(o.ID), q) ||
			strings.Contains(strings.ToLower(o.Client), q) ||
			strings.Contains(strings.ToLower(o.City), q)) {
			continue
		}
		if len(picked) > 0 {
			hit := false
			for _, v := range picked {
				if v == o.Status {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		out = append(out, o)
	}
	if sortCol >= 0 && sortCol < colCount {
		sort.SliceStable(out, func(i, j int) bool {
			a, b := out[i], out[j]
			if sortCol == colAmount {
				if sortAsc {
					return a.Amount < b.Amount
				}
				return a.Amount > b.Amount
			}
			ka, kb := sortKey(a), sortKey(b)
			if sortAsc {
				return ka < kb
			}
			return ka > kb
		})
	}
	return out
}

// sortKey 返回排序列的文本键（金额列单独按数值排）。
func sortKey(o *order) string {
	switch sortCol {
	case colID:
		return o.ID
	case colClient:
		return o.Client
	case colCity:
		return o.City
	case colStatus:
		return o.Status
	default:
		return o.Created
	}
}

// sum 列表金额合计。
func sum(list []*order) float64 {
	var v float64
	for _, o := range list {
		v += o.Amount
	}
	return v
}

// money 金额格式化（千分位 + 两位小数）。
func money(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	dot := strings.IndexByte(s, '.')
	intPart, frac := s[:dot], s[dot:]
	var b strings.Builder
	for i, ch := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	return "¥" + b.String() + frac
}

// stateOf 状态 → 行状态（整行着色）。
func stateOf(s string) ui.RowState {
	switch s {
	case "已付款":
		return ui.RowNormal
	case "待确认":
		return ui.RowWarn
	case "已取消":
		return ui.RowDanger
	default:
		return ui.RowDisabled
	}
}

// statusColor 状态文本颜色。
func statusColor(s string) string {
	switch s {
	case "已付款":
		return ui.ColSuccess
	case "待确认":
		return ui.ColWarn
	case "已取消":
		return ui.ColDanger
	default:
		return ui.ColTextMuted
	}
}

// ---- 交互 ----

// simulateLoad 切换加载骨架（900ms 后自动结束）。
func simulateLoad() {
	if loading.Swap(true) {
		loading.Store(false)
		tip = "已结束加载"
		ui.RequestRedraw()
		return
	}
	tip = "正在加载…"
	ui.RequestRedraw()
	time.AfterFunc(900*time.Millisecond, func() {
		loading.Store(false)
		ui.RequestRedraw()
	})
}

// voidSelected 把选中行改成「已取消」（批量操作示例）。
func voidSelected(cur []*order) {
	idx := ui.TableSelectedIndices(tableKey, len(cur))
	if len(idx) == 0 {
		tip = "先勾选要作废的订单"
		ui.RequestRedraw()
		return
	}
	n := 0
	for _, i := range idx {
		if i < 0 || i >= len(cur) || cur[i].Status == "已取消" {
			continue
		}
		cur[i].Status = "已取消"
		n++
	}
	tip = fmt.Sprintf("已作废 %d 条（本页勾选 %d 条）", n, len(idx))
	ui.RequestRedraw()
}

// exportCSV 导出当前筛选结果（Toast 里给出完整路径，方便找文件）。
func exportCSV() {
	path := "orders-export.csv"
	if err := ui.TableExportCSV(tableKey, path); err != nil {
		ui.ToastShow(err.Error())
		return
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	tip = "已导出 " + path
	ui.ToastShow(tip)
}

// copyTSV 复制当前筛选结果到剪贴板。
func copyTSV() {
	if ui.TableCopyTSV(tableKey) {
		tip = "已复制到剪贴板，可直接粘进 Excel"
		ui.ToastShow(tip)
		return
	}
	tip = "复制失败"
	ui.ToastShow(tip)
}

// ---- 界面 ----

func view() *ui.Node {
	all := rows()
	pages := (len(all) + size - 1) / size
	if pages < 1 {
		pages = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * size
	if start > len(all) {
		start = len(all)
	}
	end := start + size
	if end > len(all) {
		end = len(all)
	}
	cur := all[start:end]

	// 行集合变化（翻页 / 搜索 / 排序 / 筛选）就清空选中，保证下标含义稳定。
	next := fmt.Sprintf("%d|%d|%s|%d|%v", page, size, search, sortCol, sortAsc)
	if next != scope {
		scope = next
		ui.ClearTableSelection(tableKey)
	}
	// 调试用：-select N 预选前 N 行（必须放在 scope 清空之后，否则被清掉）。
	if presetSel > 0 {
		n := presetSel
		presetSel = 0
		if n > len(cur) {
			n = len(cur)
		}
		idx := make([]int, 0, n)
		for i := 0; i < n; i++ {
			idx = append(idx, i)
		}
		ui.SetTableSelectedRows(tableKey, idx)
	}
	if presetActive >= 0 {
		row := presetActive
		presetActive = -1
		ui.SetTableActiveRow(tableKey, row)
	}

	skeleton := size
	if skeleton > 8 {
		skeleton = 8
	}

	table := ui.TableV(ui.TableVConfig{
		Key:          tableKey,
		Headers:      []string{"订单号", "客户", "城市", "金额", "状态", "创建时间"},
		Widths:       []float32{120, 0, 100, 140, 100, 120},
		RowH:         36,
		Height:       360,
		Count:        len(cur),
		Resizable:    true,
		Checkable:    true,
		Selectable:   true,
		SelectStyle:  selectStyle,
		ColMenu:      true,
		FreezeCols:   1,
		Editable:     true,
		Keyboard:     true,
		ColAlign:     []ui.Align{ui.AlignStart, ui.AlignStart, ui.AlignStart, ui.AlignEnd, ui.AlignStart, ui.AlignStart},
		SortCol:      sortCol,
		SortAsc:      sortAsc,
		Filters:      [][]string{nil, nil, nil, nil, orderStatus, nil},
		Loading:      loading.Load(),
		SkeletonRows: skeleton,
		EmptyText:    "没有匹配的订单，试试清空搜索或状态筛选",

		OnSort: func(col int) {
			if sortCol == col {
				sortAsc = !sortAsc
			} else {
				sortCol, sortAsc = col, true
			}
			page = 1
			ui.RequestRedraw()
		},
		OnFilter: func(col int) {
			page = 1
			tip = fmt.Sprintf("第 %d 列筛选已更新", col+1)
		},
		OnCheck: func(i int, on bool) {
			if i >= 0 && i < len(cur) {
				tip = fmt.Sprintf("%s %s", cur[i].ID, map[bool]string{true: "已勾选", false: "已取消勾选"}[on])
			}
			ui.RequestRedraw()
		},
		OnCheckAll: func(on bool) {
			tip = map[bool]string{true: "已全选本页", false: "已取消全选"}[on]
			ui.RequestRedraw()
		},
		RowState: func(i int) ui.RowState {
			if i < 0 || i >= len(cur) {
				return ui.RowNormal
			}
			return stateOf(cur[i].Status)
		},
		OnRow: func(i int) {
			if i >= 0 && i < len(cur) {
				tip = fmt.Sprintf("选中 %s · %s", cur[i].ID, cur[i].Client)
			}
			ui.RequestRedraw()
		},
		CellValue: func(i, col int) string {
			if i < 0 || i >= len(cur) {
				return ""
			}
			o := cur[i]
			switch col {
			case colID:
				return o.ID
			case colClient:
				return o.Client
			case colCity:
				return o.City
			case colAmount:
				return strconv.FormatFloat(o.Amount, 'f', 2, 64)
			case colStatus:
				return o.Status
			default:
				return o.Created
			}
		},
		OnEdit: func(i, col int, v string) {
			if i < 0 || i >= len(cur) {
				return
			}
			o := cur[i]
			v = strings.TrimSpace(v)
			if v == "" {
				tip = "内容不能为空"
				ui.RequestRedraw()
				return
			}
			switch col {
			case colAmount:
				f, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", ""), 64)
				if err != nil || f < 0 {
					tip = "金额要填非负数字：" + v
					ui.RequestRedraw()
					return
				}
				o.Amount = f
				tip = fmt.Sprintf("%s 金额改为 %s", o.ID, money(f))
			case colStatus:
				valid := false
				for _, s := range orderStatus {
					if s == v {
						valid = true
						break
					}
				}
				if !valid {
					tip = "状态只能是：" + strings.Join(orderStatus, " / ")
					ui.RequestRedraw()
					return
				}
				o.Status = v
				tip = fmt.Sprintf("%s 状态改为 %s", o.ID, v)
			case colID:
				o.ID = v
				tip = "订单号改为 " + v
			case colClient:
				o.Client = v
				tip = fmt.Sprintf("%s 客户改为 %s", o.ID, v)
			case colCity:
				o.City = v
				tip = fmt.Sprintf("%s 城市改为 %s", o.ID, v)
			default:
				o.Created = v
				tip = fmt.Sprintf("%s 创建时间改为 %s", o.ID, v)
			}
			ui.RequestRedraw()
		},
		Export: func() ([]string, [][]string) {
			list := rows()
			body := make([][]string, 0, len(list))
			for _, o := range list {
				body = append(body, []string{o.ID, o.Client, o.City,
					strconv.FormatFloat(o.Amount, 'f', 2, 64), o.Status, o.Created})
			}
			return []string{"订单号", "客户", "城市", "金额", "状态", "创建时间"}, body
		},
		Row: func(i int) []*ui.Node {
			o := cur[i]
			return []*ui.Node{
				ui.Text(o.ID).St(ui.St().Text(12, 500, ui.ColText)),
				ui.Text(o.Client).St(ui.St().Text(12, 400, ui.ColTextDim)),
				ui.Text(o.City).St(ui.St().Text(12, 400, ui.ColTextDim)),
				ui.Text(money(o.Amount)).St(ui.St().Text(12, 500, ui.ColText)),
				ui.Text(o.Status).St(ui.St().Text(11, 600, statusColor(o.Status))),
				ui.Text(o.Created).St(ui.St().Text(11.5, 400, ui.ColTextMuted)),
			}
		},
		Footer: []*ui.Node{
			ui.Text("本页合计").St(ui.St().Text(11.5, 600, ui.ColTextMuted)),
			ui.Text("").Grow(1),
			ui.Text(money(sum(cur))).St(ui.St().Text(12, 600, ui.ColPrimary)),
			ui.Text(""),
			ui.Text(fmt.Sprintf("%d 条", len(cur))).St(ui.St().Text(11.5, 500, ui.ColTextMuted)),
			ui.Text(""),
		},
	})

	toolbar := ui.Row(
		ui.Input("demo-search", search, "搜索订单号 / 客户 / 城市", func(v string) {
			search = v
			page = 1
			ui.RequestRedraw()
		}).St(ui.St().W(250)),
		ui.Btn("模拟加载", ui.BtnGhost, simulateLoad),
		ui.Btn("批量作废", ui.BtnGhost, func() { voidSelected(cur) }),
		ui.Btn("导出 CSV", ui.BtnGhost, exportCSV),
		ui.Btn("复制 TSV", ui.BtnGhost, copyTSV),
		ui.Btn("清空选中", ui.BtnGhost, func() {
			ui.ClearTableSelection(tableKey)
			tip = "已清空选中"
			ui.RequestRedraw()
		}),
		ui.Btn("选中样式", ui.BtnGhost, func() {
			if selectStyle == ui.TableSelectTint {
				selectStyle = ui.TableSelectBar
				tip = "选中样式：仅左侧主色条（保留状态色 / 斑马纹）"
			} else {
				selectStyle = ui.TableSelectTint
				tip = "选中样式：淡主色底 + 左侧主色条"
			}
			ui.RequestRedraw()
		}),
		ui.Box().Grow(1),
		ui.Text(fmt.Sprintf("筛选后 %d 条", len(all))).St(ui.St().Text(11.5, 400, ui.ColTextMuted)),
	).St(ui.St().GapOf(8)).AlignTo(ui.AlignCenter)

	pager := ui.TablePager(ui.TablePagerOptions{
		Key:      tableKey,
		Page:     page,
		PageSize: size,
		Total:    len(all),
		Sizes:    []int{5, 10, 20, 50},
		OnChange: func(p, s int) {
			page, size = p, s
			ui.RequestRedraw()
		},
	})

	status := ui.Row(
		ui.Text(fmt.Sprintf("第 %d / %d 页 · 已选 %d 条 · 筛选后合计 %s",
			page, pages, ui.TableSelectedCount(tableKey, len(cur)), money(sum(all)))).
			St(ui.St().Text(11.5, 400, ui.ColTextMuted)),
		ui.Box().Grow(1),
		ui.Text(tip).St(ui.St().Text(11.5, 500, ui.ColPrimary)),
	).St(ui.St().GapOf(12)).AlignTo(ui.AlignCenter)

	return ui.Column(
		ui.Stack(
			ui.Column(
				ui.Title("订单表 · TableV 完整示例",
					"搜索 / 排序 / 列筛选 / 列显隐 / 冻结首列 / 多选批量 / 单元格编辑 / 分页 / 导出"),
				toolbar,
				table,
				pager,
				status,
			).St(ui.St().GapOf(12)),
			// 轻提示层：ToastShow 只有把它放进树里才会真正显示（导出 / 复制的反馈）。
			ui.ToastLayer(),
		),
	).St(ui.St().Padding(20))
}
