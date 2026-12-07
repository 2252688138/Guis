//go:build !windows

package main

// hideConsoleWindow 非 Windows 平台运行时不会附带独立控制台窗口，空实现。
func hideConsoleWindow() {}
