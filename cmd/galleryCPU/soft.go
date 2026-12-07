// guis — galleryCPU：ui/softui 桥接（主题映射 / 指针 / 键盘）
// 本文件属于 main 包，负责把画布收到的原生事件转给框架内置的 CPU 组件库。
//
// 十四个分类页里的控件（按钮 / 输入框 / 下拉 / 表格 / 树 / 弹窗 / 抽屉…）几乎全部
// 来自 ui/softui —— 命中、聚焦、展开态、拖动都由框架维护，页面代码只描述布局。

package main

import (
	"fmt"

	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// softIME softui → 平台输入法的桥：把输入框光标矩形转给 ui.App，
// Windows 端再由 App 转给 Window.SetIMECompRect，候选框就跟着光标走。
type softIME struct{}

func (softIME) SetTextInputRect(x, y, w, h float32) {
	if cur := ui.Current(); cur != nil {
		cur.SetTextInputRect(x, y, w, h)
	}
}

// softPal 把 galleryCPU 的调色板映射成 softui 主题，两套皮保持一致。
func softPal(p pal) softui.Palette {
	return softui.Palette{
		BG: p.bg, Panel: p.panel, Card: p.card, Border: p.border,
		Ink: p.ink, InkSub: p.inkSub, Muted: p.muted,
		Accent: p.accent, Accent2: p.accent2,
		OK: p.ok, Warn: p.warn, Danger: p.danger,
		Selection: p.sel, Shadow: "rgba(0,0,0,0.28)",
	}
}

// softCtx 懒创建 softui 上下文，并让主题跟随当前配色（深浅切换即时生效）。
func (a *app) softCtx(p pal) *softui.Ctx {
	if a.soft == nil {
		a.soft = softui.New(a.surf, softPal(p))
		a.soft.SetIMEHost(softIME{})
	}
	a.soft.SetPalette(softPal(p))
	return a.soft
}

// softMove 指针移动。
func (a *app) softMove(x, y float32) {
	if a.soft == nil {
		return
	}
	a.soft.OnPointerMove(x, y, true)
}

// softWheel 把滚轮量转给 softui（表格 / 列表 / 树等组件内部滚动）。
func (a *app) softWheel(dy float32) {
	if a.soft == nil {
		return
	}
	a.soft.OnWheel(dy)
}

// softClick 一次点击（同位置按下 + 抬起）。
func (a *app) softClick(x, y float32) {
	if a.soft == nil {
		return
	}
	a.soft.OnPointerDown(x, y)
	a.soft.OnPointerUp(x, y)
}

// softDrag 拖动（首帧补一次按下，否则滑块 / 滚动条拿不到 active 状态）。
func (a *app) softDrag(x, y float32) {
	if a.soft == nil {
		return
	}
	if !a.soft.Down() {
		a.soft.OnPointerDown(x, y)
	}
	a.soft.OnPointerMove(x, y, true)
}

// softInput 输入法上屏 / 直接输入的文本：先清组字预览，再插入焦点输入框。
func (a *app) softInput(s string) {
	if debugOn {
		fmt.Printf("[cpu] input %q focus=%q\n", s, a.softFocus())
	}
	if a.soft == nil {
		return
	}
	a.soft.SetComposing("")
	a.soft.OnInput(s)
}

// softFocus 当前 softui 焦点控件 id（调试用）。
func (a *app) softFocus() string {
	if a.soft == nil {
		return ""
	}
	return a.soft.Focus()
}

// softCompose 输入法组字中：把预览串交给 softui 画在光标处。
func (a *app) softCompose(text string) {
	if a.soft == nil {
		return
	}
	a.soft.SetComposing(text)
}

// softKey 非文本按键（Windows 虚拟键码 → softui 的按键名）。
func (a *app) softKey(code uint32) {
	if a.soft == nil {
		return
	}
	name := ""
	switch code {
	case 8:
		name = "backspace"
	case 9:
		name = "tab"
	case 13:
		name = "enter"
	case 27:
		name = "esc"
	case 35:
		name = "end"
	case 36:
		name = "home"
	case 37:
		name = "left"
	case 38:
		name = "up"
	case 39:
		name = "right"
	case 40:
		name = "down"
	case 46:
		name = "delete"
	}
	if name == "" {
		return
	}
	a.soft.OnKey(softui.KeyEvent{Key: name})
}
