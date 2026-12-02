//go:build windows

// guis — UTF-16 字符串转换

package win32

import (
	"strings"
	"syscall"
)

// strToUTF16 等价于已弃用的 syscall.StringToUTF16（结果带结尾 NUL），
// 但输入含 NUL 时不 panic，而是截断到首个 NUL。
//
// 窗口标题、对话框路径、剪贴板文本、托盘提示等常来自用户数据或外部程序，
// 一个意外的 NUL 不该让整个进程崩掉（syscall.StringToUTF16 会直接 panic）。
func strToUTF16(s string) []uint16 {
	if i := strings.IndexByte(s, 0); i >= 0 {
		s = s[:i]
	}
	out, err := syscall.UTF16FromString(s)
	if err != nil {
		return []uint16{0}
	}
	return out
}
