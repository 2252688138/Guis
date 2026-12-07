//go:build windows

package ui

import "syscall"

var procGetCaretBlinkTime = syscall.NewLazyDLL("user32.dll").NewProc("GetCaretBlinkTime")

// caretBlinkMillis 系统的光标闪烁间隔（毫秒）。
// Windows 默认 530ms；取不到或返回值离谱时回退到默认值。
func caretBlinkMillis() int64 {
	if err := procGetCaretBlinkTime.Find(); err != nil {
		return 530
	}
	v, _, _ := procGetCaretBlinkTime.Call()
	if v < 100 || v > 2000 {
		return 530
	}
	return int64(v)
}
