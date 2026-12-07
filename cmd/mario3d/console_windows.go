//go:build windows

package main

import "golang.org/x/sys/windows"

var (
	modKernel32          = windows.NewLazySystemDLL("kernel32.dll")
	modUser32            = windows.NewLazySystemDLL("user32.dll")
	procGetConsoleWindow = modKernel32.NewProc("GetConsoleWindow")
	procShowWindow       = modUser32.NewProc("ShowWindow")
)

// hideConsoleWindow 隐藏随 exe 一起弹出的控制台黑窗口。
//
// 根治办法是编译时加 `-H windowsgui`（链接成 GUI 子系统，进程压根没有控制台），
// README 里的构建命令已经带上；这里只是兜底：偶尔有人直接 `go build` / `go run`，
// 也不至于留一个黑窗口杵在那里。GUI 子系统下 GetConsoleWindow 返回 0，本函数直接返回。
func hideConsoleWindow() {
	hwnd, _, _ := procGetConsoleWindow.Call()
	if hwnd == 0 {
		return
	}
	const swHide = 0
	_, _, _ = procShowWindow.Call(hwnd, swHide)
}
