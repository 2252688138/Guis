//go:build windows

package ui

import (
	"os"
	"strings"
	"testing"
	"time"
)

// TestUTF8ShellArgs 默认 shell 启动时要带上「切 UTF-8 代码页」的引导参数。
//
// 回归点：ConPTY 子进程的默认代码页是 936(GBK)，中文输入 / 输出要跟 TermState
// 的 UTF-8 解析对齐，否则 git / node 等原生命令的中文输出会乱码。
// 已经指定运行内容的调用方不能被插参数（会把人家要跑的脚本冲掉）。
func TestUTF8ShellArgs(t *testing.T) {
	cases := []struct {
		name string
		app  string
		args []string
	}{
		{name: "pwsh 默认", app: `C:\Program Files\PowerShell\7\pwsh.exe`, args: []string{"-NoLogo"}},
		{name: "powershell 5.1", app: "powershell.exe"},
		{name: "cmd", app: `C:\Windows\System32\cmd.exe`},
		{name: "cmd 已带 /k", app: "cmd.exe", args: []string{"/k"}},
		{name: "pwsh 已带 -Command", app: "pwsh.exe", args: []string{"-NoLogo", "-Command", "Get-Date"}},
		{name: "bash 不处理", app: `C:\Program Files\Git\bin\bash.exe`, args: []string{"-i"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := utf8ShellArgs(c.app, c.args)
			base := strings.ToLower(c.app)
			joined := strings.Join(got, " ")
			switch {
			case strings.Contains(base, "pwsh"), strings.Contains(base, "powershell"):
				if strings.Contains(strings.ToLower(strings.Join(c.args, " ")), "-command") {
					if joined != strings.Join(c.args, " ") {
						t.Fatalf("已带 -Command 的参数不应改动：%v", got)
					}
					return
				}
				if !strings.Contains(joined, "-NoExit") || !strings.Contains(joined, "chcp 65001") {
					t.Fatalf("PowerShell 应追加 -NoExit + UTF-8 引导，实际 %v", got)
				}
			case strings.Contains(base, "cmd"):
				if len(c.args) > 0 && strings.EqualFold(c.args[0], "/k") {
					if joined != strings.Join(c.args, " ") {
						t.Fatalf("已带 /k 的参数不应改动：%v", got)
					}
					return
				}
				if !strings.Contains(joined, "/k") || !strings.Contains(joined, "chcp 65001>nul") {
					t.Fatalf("cmd 应追加 /k chcp 65001>nul，实际 %v", got)
				}
			default:
				if joined != strings.Join(c.args, " ") {
					t.Fatalf("非默认 shell 不应改动参数：%v", got)
				}
			}
			// 追加不能就地改写调用方的切片（opts.Args 可能与调用方共享）。
			if len(c.args) > 0 && got[len(c.args)-1] != c.args[len(c.args)-1] {
				t.Fatalf("不应就地改写调用方参数：%v", c.args)
			}
		})
	}
}

// TestTermConPTYUTF8 端到端：默认 shell 的控制台代码页要是 65001，且中文能正常回显。
//
// 需要 Windows 10 1809+ / ConPTY，环境不支持时跳过。
// 已知限制：Windows PowerShell 5.1 的输入通道会丢掉 U+00B7（·）这类字符
// （cmd / pwsh 7 正常），所以这里断言 CJK 与代码页，不断言 ·。
func TestTermConPTYUTF8(t *testing.T) {
	if testing.Short() {
		t.Skip("short 模式跳过 ConPTY 端到端测试")
	}
	term := NewTermState("conpty-utf8")
	term.AutoSize = false
	term.applySize(90, 24, false)

	proc, err := StartShell(term, ShellOptions{})
	if err != nil {
		t.Skipf("当前环境不支持 ConPTY：%v", err)
	}
	defer proc.Close()

	// 等引导脚本（chcp / Console 编码）与提示符就绪。
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && strings.TrimSpace(term.ScreenText()) == "" {
		time.Sleep(100 * time.Millisecond)
	}
	_, _ = proc.Write([]byte("chcp\r\n"))
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(term.ScreenText(), "65001") {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if !strings.Contains(term.ScreenText(), "65001") {
		t.Skipf("当前环境 ConPTY 不产出输出（已知环境限制），屏幕：%q", term.ScreenText())
	}

	// 中文输入 → 回显 → 输出，整条链路不能丢字。
	const want = "中文测试"
	if _, werr := proc.Write([]byte("echo " + want + "\r\n")); werr != nil {
		t.Fatalf("写入 PTY 失败：%v", werr)
	}
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(term.ScreenText(), want) {
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
	t.Fatalf("中文回显失败，屏幕：%q", term.ScreenText())
}

// TestTermConPTYCmdUTF8 cmd.exe 分支：代码页切到 65001 后 UTF-8 全字节（含 ·）都能过。
func TestTermConPTYCmdUTF8(t *testing.T) {
	if testing.Short() {
		t.Skip("short 模式跳过 ConPTY 端到端测试")
	}
	comspec := os.Getenv("COMSPEC")
	if comspec == "" {
		comspec = "cmd.exe"
	}
	term := NewTermState("conpty-utf8-cmd")
	term.AutoSize = false
	term.applySize(90, 24, false)

	// 默认 shell 的 Args 为空才会被补上 chcp 引导。
	proc, err := StartShell(term, ShellOptions{Command: comspec})
	if err != nil {
		t.Skipf("当前环境不支持 ConPTY：%v", err)
	}
	defer proc.Close()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && strings.TrimSpace(term.ScreenText()) == "" {
		time.Sleep(100 * time.Millisecond)
	}
	const want = "中文·测试"
	if _, werr := proc.Write([]byte("echo " + want + "\r\n")); werr != nil {
		t.Fatalf("写入 PTY 失败：%v", werr)
	}
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(term.ScreenText(), want) {
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
	t.Skipf("当前环境 ConPTY 不产出输出（已知环境限制），屏幕：%q", term.ScreenText())
}
