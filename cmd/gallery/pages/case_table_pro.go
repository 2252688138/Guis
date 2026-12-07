// guis — gallery 页面拆分：表格增强演示
// 覆盖 TableV 的新能力：多选、行状态着色、列筛选、列显隐、冻结列翻列、
// 单元格编辑、空态 / 加载骨架、导出 CSV / 复制 TSV，以及分页器 TablePager。

package pages

import (
	"fmt"
	"strconv"

	"github.com/2252688138/Guis/ui"
)

// proOrder 订单演示数据。
type proOrder struct {
	id, client, status string
	amount             float64
}

var proOrders = []proOrder{
	{"A1024", "星河科技", "已付款", 12800},
	{"A1025", "云图设计", "待确认", 4600},
	{"A1026", "极慧软件", "已付款", 23800},
	{"A1027", "南风传媒", "已取消", 900},
	{"A1028", "白鹭数据", "已付款", 15600},
	{"A1029", "青柠电商", "待确认", 3200},
	{"A1030", "木星智造", "已付款", 41200},
	{"A1031", "桃源物流", "已取消", 1800},
	{"A1032", "流云教育", "已付款", 7600},
	{"A1033", "海石医疗", "待确认", 9900},
	{"A1034", "松间文旅", "已付款", 6300},
	{"A1035", "轻舟出版", "已付款", 21400},
}

var (
	proPage    = 1
	proSize    = 5
	proLoading bool
	proTip     = "双击「金额」单元格可编辑，回车提交"
)

const proTableKey = "suite-table-pro"

// proFiltered 按组件里当前的列筛选值过滤演示数据。
func proFiltered() []proOrder {
	picked := ui.TableFilterValues(proTableKey, 3)
	if len(picked) == 0 {
		return proOrders
	}
	out := make([]proOrder, 0, len(proOrders))
	for _, r := range proOrders {
		for _, v := range picked {
			if v == r.status {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// proExport 供「导出 CSV / 复制 TSV」使用的数据回调。
func proExport() ([]string, [][]string) {
	rows := proFiltered()
	body := make([][]string, 0, len(rows))
	for _, r := range rows {
		body = append(body, []string{r.id, r.client, strconv.FormatFloat(r.amount, 'f', 2, 64), r.status})
	}
	return []string{"订单号", "客户", "金额", "状态"}, body
}

// suiteTableProCard 表格增强卡片。
func suiteTableProCard() *ui.Node {
	rows := proFiltered()
	pages := (len(rows) + proSize - 1) / proSize
	if pages < 1 {
		pages = 1
	}
	if proPage > pages {
		proPage = pages
	}
	start := (proPage - 1) * proSize
	if start > len(rows) {
		start = len(rows)
	}
	end := start + proSize
	if end > len(rows) {
		end = len(rows)
	}
	view := rows[start:end]

	table := ui.TableV(ui.TableVConfig{
		Key:        proTableKey,
		Headers:    []string{"订单号", "客户", "金额", "状态"},
		Widths:     []float32{110, 0, 120, 96},
		RowH:       36,
		Height:     250,
		Count:      len(view),
		Resizable:  true,
		Checkable:  true,
		ColMenu:    true,
		FreezeCols: 1,
		Editable:   true,
		ColAlign:   []ui.Align{ui.AlignStart, ui.AlignStart, ui.AlignEnd, ui.AlignStart},
		Loading:    proLoading,
		EmptyText:  "没有符合条件的订单",
		Filters:    [][]string{nil, nil, nil, {"已付款", "待确认", "已取消"}},
		OnFilter:   func(col int) { proPage = 1 },
		OnCheckAll: func(on bool) {
			proTip = fmt.Sprintf("全选：%v", on)
		},
		OnCheck: func(i int, on bool) {
			proTip = fmt.Sprintf("第 %d 行（%s）勾选：%v", start+i+1, view[i].id, on)
		},
		RowState: func(i int) ui.RowState {
			switch view[i].status {
			case "已付款":
				return ui.RowNormal
			case "待确认":
				return ui.RowWarn
			default:
				return ui.RowDanger
			}
		},
		CellValue: func(i, col int) string {
			if col == 2 {
				return strconv.FormatFloat(view[i].amount, 'f', 2, 64)
			}
			return ""
		},
		OnEdit: func(i, col int, v string) {
			if col == 2 {
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					view[i].amount = f
					proTip = fmt.Sprintf("%s 金额改为 %.2f", view[i].id, f)
					return
				}
			}
			proTip = "金额需要填数字"
		},
		Export: proExport,
		Row: func(i int) []*ui.Node {
			r := view[i]
			color := ui.ColSuccess
			if r.status == "待确认" {
				color = ui.ColWarn
			} else if r.status == "已取消" {
				color = ui.ColDanger
			}
			return []*ui.Node{
				ui.Text(r.id).St(ui.St().Text(12, 500, ui.ColText)),
				ui.Text(r.client).St(ui.St().Text(12, 400, ui.ColTextDim)),
				ui.Text(fmt.Sprintf("¥%.2f", r.amount)).St(ui.St().Text(12, 500, ui.ColText)),
				ui.Text(r.status).St(ui.St().Text(11, 600, color)),
			}
		},
		Footer: []*ui.Node{
			ui.Text("合计").St(ui.St().Text(11.5, 600, ui.ColTextMuted)),
			ui.Text("").Grow(1),
			ui.Text(fmt.Sprintf("¥%.2f", proTotal(view))).St(ui.St().Text(12, 600, ui.ColPrimary)),
			ui.Text(""),
		},
	})

	actions := ui.Row(
		ui.Btn("导出 CSV", ui.BtnGhost, func() {
			if err := ui.TableExportCSV(proTableKey, "table-export.csv"); err != nil {
				ui.ToastShow(err.Error())
				return
			}
			ui.ToastShow("已导出 table-export.csv")
		}),
		ui.Btn("复制 TSV", ui.BtnGhost, func() {
			if ui.TableCopyTSV(proTableKey) {
				ui.ToastShow("已复制到剪贴板，可直接粘进 Excel")
				return
			}
			ui.ToastShow("复制失败")
		}),
		ui.Btn("切换加载态", ui.BtnGhost, func() {
			proLoading = !proLoading
			ui.RequestRedraw()
		}),
		ui.Btn("清空选中", ui.BtnGhost, func() {
			ui.ClearTableSelection(proTableKey)
			proTip = "已清空选中"
		}),
		ui.Text(proTip).St(ui.St().Text(11.5, 400, ui.ColTextMuted)).Grow(1),
	).St(ui.St().GapOf(8)).AlignTo(ui.AlignCenter)

	return ui.Card(
		ui.Title("表格增强", "多选 / 行状态 / 列筛选 / 列显隐 / 冻结列 / 单元格编辑 / 分页 / 导出"),
		ui.Column(table, actions).St(ui.St().GapOf(10)),
		ui.TablePager(ui.TablePagerOptions{
			Key:      proTableKey,
			Page:     proPage,
			PageSize: proSize,
			Total:    len(rows),
			Sizes:    []int{5, 10, 20},
			OnChange: func(p, s int) {
				proPage, proSize = p, s
				ui.RequestRedraw()
			},
		}),
	)
}

// proTotal 当前页金额合计。
func proTotal(rows []proOrder) float64 {
	var sum float64
	for _, r := range rows {
		sum += r.amount
	}
	return sum
}
