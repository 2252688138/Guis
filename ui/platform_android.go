//go:build android

// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import "errors"

// ---- 托盘（移动端没有系统托盘，保留同名 API 让业务代码一套编译）----
//
// TrayItem 由 platform_unix.go（!windows && !js）提供，这里只补托盘对象本身。

// Tray 托盘图标（Android 端占位）。
type Tray struct {
	tooltip string
}

// NewTray 创建托盘：Android 端没有系统托盘，恒返回「不支持」错误。
func NewTray(tooltip string, onClick func(), items []TrayItem, onMenu func(id int)) (*Tray, error) {
	return &Tray{tooltip: tooltip}, errors.New("ui: Android 端没有系统托盘")
}

// SetTooltip 更新提示（空实现）。
func (t *Tray) SetTooltip(s string) {
	if t != nil {
		t.tooltip = s
	}
}

// SetItems 更新菜单（空实现）。
func (t *Tray) SetItems(items []TrayItem) {}

// Notify 气泡通知（Android 端不支持，空实现）。
func (t *Tray) Notify(title, msg string) {}

// Remove 移除托盘（空实现）。
func (t *Tray) Remove() {}
