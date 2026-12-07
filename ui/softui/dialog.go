// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 系统能力封装：文件对话框（走 ui 的平台 API）+ 自绘菜单（原生菜单需要 HWND，
// 跨平台没法统一，这里用自绘菜单保证三端行为一致）。

import (
	"strconv"

	"github.com/2252688138/Guis/ui"
)

// 菜单尺寸参数（逻辑像素）。
const (
	menuRowH float32 = 28
	menuPad  float32 = 6
	menuMinW float32 = 140
)

// PickFile 打开文件对话框（单选）；平台不支持时返回 "" 与 false。
func PickFile(title, filter string) (string, bool) {
	return ui.OpenFileDialog(title, filter)
}

// SaveFile 保存文件对话框；defExt 不带点（如 "txt"）。
func SaveFile(title, filter, defExt string) (string, bool) {
	return ui.SaveFileDialog(title, filter, defExt)
}

// PickFolder 选择文件夹；平台不支持时返回 "" 与 false。
func PickFolder(title string) (string, bool) {
	return ui.PickFolderDialog(title)
}

// PickFiles 多选文件（异步，回调在 UI 线程）；平台不支持时不会回调。
func PickFiles(title, filter string, fn func(paths []string)) {
	if fn == nil {
		return
	}
	ui.PickFilesAsync(title, filter, fn)
}

// PopupMenu 在 anchor 下方自绘一个菜单（items 变化不影响状态；比 Menu 多了开合与回调）。
//
// open 为打开状态（调用方持有）；点选后置 false 并回调下标，Esc 只关闭不回调。
// 菜单项参与无障碍导出，但不进 Tab 焦点链（跳过）。
func (c *Ctx) PopupMenu(id string, anchor ui.RectF, items []string, open *bool, onPick func(i int)) {
	if open == nil || !*open || len(items) == 0 {
		return
	}
	p := c.Pal
	// Esc 关闭：在按键队列里查一次（不消费，交给上层弹层处理）。
	for _, ev := range c.keys {
		if ev.Key == "esc" {
			*open = false
			return
		}
	}
	w := menuMinW
	for _, it := range items {
		if tw, _ := c.Measure(it, fsBody, wtRegular); tw+menuPad*4 > w {
			w = tw + menuPad * 4
		}
	}
		panel := ui.Rect(anchor.X, anchor.Y+anchor.H+4, w, float32(len(items))*menuRowH+menuPad*2)
	sw, _ := c.S.Size()
	if lim := float32(sw); panel.X+panel.W > lim {
		panel.X = lim - panel.W - 6
	}
	if panel.X < 6 {
		panel.X = 6
	}
	c.S.Shadow(panel, 8, 14, 0, 4, p.Shadow)
	c.S.FillRoundRect(panel, 8, p.Card)
	c.S.StrokeRoundRect(panel, 8, 1, p.Border)
	for i, it := range items {
		r := ui.Rect(panel.X+menuPad, panel.Y+menuPad+float32(i)*menuRowH, panel.W-menuPad*2, menuRowH)
		mid := id + "#" + strconv.Itoa(i)
		c.SkipFocus(mid)
		hov := c.area(mid, r)
		if hov {
			c.S.FillRoundRect(r, 5, p.Selection)
		}
		c.TextIn(r, it, fsBody, wtRegular, p.Ink, ui.SurfaceAlignLeft)
		c.a11y(mid, ui.A11yMenuItem, it, "")
		if c.hit(mid) {
			*open = false
			if onPick != nil {
				onPick(i)
			}
			return
		}
	}
}
