//go:build windows

package main

import "syscall"

var (
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	user32            = syscall.NewLazyDLL("user32.dll")
	procGetConsoleWnd = kernel32.NewProc("GetConsoleWindow")
	procShowWindow    = user32.NewProc("ShowWindow")
)

// hideConsoleWindow 兜底隐藏控制台窗口（根治办法是编译时加 -H windowsgui）。
func hideConsoleWindow() {
	h, _, _ := procGetConsoleWnd.Call()
	if h != 0 {
		procShowWindow.Call(h, 0) // SW_HIDE
	}
}
