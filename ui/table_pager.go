// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

// 表格配套能力：分页器 + 导出 CSV / 复制 TSV。
//
//	ui.TablePager(ui.TablePagerOptions{
//	    Key: "Users", Page: page, PageSize: size, Total: len(users),
//	    OnChange: func(p, s int) { page, size = p, s },
//	})
//
//	ui.TableExportCSV("Users", "users.csv")   // 依赖建表时的 Export 回调
//	ui.TableCopyTSV("Users")

// TablePagerOptions 分页器参数（总数 / 每页条数 / 页码一体）。
type TablePagerOptions struct {
	// Key 分页器标识（内部按钮 Key 前缀）。
	Key string
	// Page 当前页（1 起；越界会自动夹紧）。
	Page int
	// PageSize 每页条数（<=0 时按 20）。
	PageSize int
	// Total 总条数。
	Total int
	// Sizes 每页条数候选（默认 10 / 20 / 50 / 100）；点一下切到下一档并回到第 1 页。
	Sizes []int
	// OnChange 页码或每页条数变化回调。
	OnChange func(page, size int)
}

// TablePager 表格分页器：共 N 条 + 每页条数切换 + 数字页码（复用 Pager）。
func TablePager(o TablePagerOptions) *Node {
	if o.Key == "" {
		o.Key = "pager"
	}
	if o.PageSize <= 0 {
		o.PageSize = 20
	}
	pages := (o.Total + o.PageSize - 1) / o.PageSize
	if pages < 1 {
		pages = 1
	}
	page := o.Page
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}

	sizes := o.Sizes
	if len(sizes) == 0 {
		sizes = []int{10, 20, 50, 100}
	}
	nextSize := sizes[0]
	for i, s := range sizes {
		if s == o.PageSize {
			nextSize = sizes[(i+1)%len(sizes)]
			break
		}
	}

	sizeBtn := Text(fmt.Sprintf("%d 条/页", o.PageSize)).
		St(St().Text(11.5, 500, ColTextDim).PadXY(8, 5).R(7).
			BgC(ColBgSoft).Stroke(1, ColStroke))
	sizeBtn.K(o.Key + "-size").Tap(func() {
		if o.OnChange != nil {
			o.OnChange(1, nextSize)
		}
		RequestRedraw()
	})

	return Row(
		Text(fmt.Sprintf("共 %d 条", o.Total)).St(St().Text(11.5, 400, ColTextMuted)),
		Box().Grow(1),
		sizeBtn,
		Pager(PagerOptions{
			Key:   o.Key + "-pages",
			Page:  page,
			Total: pages,
			OnPick: func(p int) {
				if o.OnChange != nil {
					o.OnChange(p, o.PageSize)
				}
			},
		}),
	).St(St().GapOf(10).PadXY(12, 8)).AlignTo(AlignCenter)
}

// TableExportData 取建表时登记的数据（Export 回调）。
func TableExportData(key string) (headers []string, rows [][]string, ok bool) {
	fn := tableExporters[key]
	if fn == nil {
		return nil, nil, false
	}
	h, r := fn()
	return h, r, true
}

// TableExportCSV 把表格数据导出为 CSV（UTF-8 BOM + CRLF，Excel 直接可读）。
func TableExportCSV(key, path string) error {
	headers, rows, ok := TableExportData(key)
	if !ok {
		return fmt.Errorf("表格 %q 未登记 Export 回调", key)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString("\ufeff"); err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.UseCRLF = true
	if len(headers) > 0 {
		if err := w.Write(headers); err != nil {
			return err
		}
	}
	for _, r := range rows {
		if err := w.Write(r); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// TableCopyTSV 把表格数据（表头 + 所有行）以 TSV 复制到剪贴板，
// 可直接粘进 Excel / WPS。
func TableCopyTSV(key string) bool {
	headers, rows, ok := TableExportData(key)
	if !ok {
		return false
	}
	var b strings.Builder
	if len(headers) > 0 {
		b.WriteString(strings.Join(headers, "\t"))
		b.WriteString("\n")
	}
	for _, r := range rows {
		b.WriteString(strings.Join(r, "\t"))
		b.WriteString("\n")
	}
	return ClipboardSetText(b.String())
}
