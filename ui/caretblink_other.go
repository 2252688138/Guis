//go:build !windows

package ui

// caretBlinkMillis 非 Windows 平台用固定间隔（与 Windows 默认 530ms 一致）。
func caretBlinkMillis() int64 { return 530 }
