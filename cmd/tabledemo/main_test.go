package main

import (
	"os"
	"strings"
	"testing"

	"github.com/2252688138/Guis/ui"
)

// findBtn 按文案找按钮（Btn 的文案存在 Node.Text）。
func findBtn(n *ui.Node, label string) *ui.Node {
	if n == nil {
		return nil
	}
	if n.OnClick != nil && n.Text == label {
		return n
	}
	for _, c := range n.Children {
		if got := findBtn(c, label); got != nil {
			return got
		}
	}
	return nil
}

// reset 复位演示状态。
func reset(n int) {
	orders = makeOrders(n)
	page, size, sortCol, sortAsc, search, scope = 1, 10, -1, true, "", ""
	ui.TableResetState(tableKey)
}

// TestDemoExportCSV 导出按钮应生成 CSV 文件。
func TestDemoExportCSV(t *testing.T) {
	reset(12)
	os.Remove("orders-export.csv")
	root := view()
	btn := findBtn(root, "导出 CSV")
	if btn == nil {
		t.Fatal("找不到「导出 CSV」按钮")
	}
	btn.OnClick()
	data, err := os.ReadFile("orders-export.csv")
	if err != nil {
		t.Fatalf("导出没有生成文件：%v", err)
	}
	defer os.Remove("orders-export.csv")
	if !strings.Contains(string(data), "订单号") || !strings.Contains(string(data), "A1000") {
		t.Fatalf("导出内容不对：%q", string(data))
	}
}

// TestDemoCopyTSV 复制按钮应把表头 + 行写进剪贴板。
func TestDemoCopyTSV(t *testing.T) {
	reset(12)
	root := view()
	btn := findBtn(root, "复制 TSV")
	if btn == nil {
		t.Fatal("找不到「复制 TSV」按钮")
	}
	btn.OnClick()
	got := ui.ClipboardText()
	if !strings.Contains(got, "订单号") || !strings.Contains(got, "A1000") {
		t.Fatalf("剪贴板内容不对：%q", got)
	}
}

// TestDemoTableRenders 表格结构：表头 + 行 + 勾选框。
func TestDemoTableRenders(t *testing.T) {
	reset(12)
	root := view()
	body := findKey(root, tableKey)
	if body == nil {
		t.Fatal("找不到表格滚动容器")
	}
	row := findKey(root, tableKey+"-r-0")
	if row == nil {
		t.Fatal("找不到第 0 行")
	}
	// 勾选框 + 6 列
	if len(row.Children) != 7 {
		t.Fatalf("行单元格数应为 7（勾选 + 6 列），实际 %d", len(row.Children))
	}
}

// TestDemoSort 点表头应切换排序列。
func TestDemoSort(t *testing.T) {
	reset(12)
	root := view()
	head := findKey(root, tableKey+"-h-0")
	if head == nil {
		// 表头单元格没设 Key 时，退化到按文案找可点击的文本节点。
		var walk func(n *ui.Node) *ui.Node
		walk = func(n *ui.Node) *ui.Node {
			if n == nil {
				return nil
			}
			if n.OnClick != nil && n.Text == "订单号" {
				return n
			}
			for _, c := range n.Children {
				if got := walk(c); got != nil {
					return got
				}
			}
			return nil
		}
		head = walk(root)
	}
	if head == nil {
		t.Fatal("找不到可点击的表头")
	}
	head.OnClick()
	if sortCol != colID || !sortAsc {
		t.Fatalf("排序状态不对：col=%d asc=%v", sortCol, sortAsc)
	}
	head.OnClick()
	if sortAsc {
		t.Fatal("再次点击应改为降序")
	}
}

// TestDemoVoidSelected 批量作废命中选中行。
func TestDemoVoidSelected(t *testing.T) {
	reset(12)
	root := view()
	ui.SetTableSelectedRows(tableKey, []int{0, 1})
	btn := findBtn(root, "批量作废")
	if btn == nil {
		t.Fatal("找不到「批量作废」按钮")
	}
	btn.OnClick()
	if orders[0].Status != "已取消" || orders[1].Status != "已取消" {
		t.Fatalf("选中行未作废：%s / %s", orders[0].Status, orders[1].Status)
	}
	if orders[2].Status == "已取消" && orders[3].Status == "已取消" {
		t.Fatal("未选中的行也被改了")
	}
}

// TestDemoToastWired 轻提示层必须在树里，否则 ToastShow 毫无反馈。
func TestDemoToastWired(t *testing.T) {
	reset(12)
	ui.ToastShow("测试提示")
	if ui.ToastLayer() == nil {
		t.Fatal("ToastShow 之后 ToastLayer 仍为空")
	}
	reset(12)
	root := view()
	if root == nil {
		t.Fatal("view 返回空")
	}
}

// findKey 按 Key 找节点。
func findKey(n *ui.Node, key string) *ui.Node {
	if n == nil {
		return nil
	}
	if n.Key == key {
		return n
	}
	for _, c := range n.Children {
		if got := findKey(c, key); got != nil {
			return got
		}
	}
	return nil
}
