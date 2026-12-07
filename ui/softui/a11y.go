// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 无障碍语义：控件在绘制时登记 role / name / value，帧末导出成一份扁平列表，
// 供宿主导出（ui.A11ySnapshot）、自动化测试、以及未来的系统级 Provider 使用。
//
// 注意：系统级无障碍（Windows IAccessible / UIA、Linux AT-SPI）仍要平台层写 COM/DBus
// Provider，本包只负责把「语义 + 矩形 + 激活动作」准备齐。

import (
	"github.com/2252688138/Guis/ui"
)

// a11yMeta 控件登记的语义。
type a11yMeta struct {
	role  ui.A11yRole
	name  string
	value string
}

// A11yItem 一个可被读屏 / 自动化识别的控件。
type A11yItem struct {
	// ID 控件 ID（命中区 ID，可直接用于 A11yInvoke）。
	ID string
	// Role 语义角色。
	Role ui.A11yRole
	// Name 可读名称（按钮文字、输入框标签）。
	Name string
	// Value 当前值（输入框文本、滑块数值）。
	Value string
	// Rect 本帧的控件矩形（逻辑像素）。
	Rect ui.RectF
	// Focused 是否持有焦点。
	Focused bool
	// Action 可执行的动作名（"click" 表示可激活）。
	Action string
}

// A11y 登记控件语义（自定义控件在绘制时调用；内置控件已自动登记）。
func (c *Ctx) A11y(id string, role ui.A11yRole, name, value string) {
	c.a11y(id, role, name, value)
}

// a11y 内部登记（role 为 None 时忽略）。
func (c *Ctx) a11y(id string, role ui.A11yRole, name, value string) {
	if id == "" || role == ui.A11yNone {
		return
	}
	if c.a11yMeta == nil {
		c.a11yMeta = make(map[string]a11yMeta, 32)
	}
	c.a11yMeta[id] = a11yMeta{role: role, name: name, value: value}
}

// snapshotA11y 帧末导出（顺序 = 本帧绘制顺序，去重）。
func (c *Ctx) snapshotA11y() {
	c.a11ySnap = c.a11ySnap[:0]
	if len(c.a11yMeta) == 0 {
		return
	}
	if c.seenIDs == nil {
		c.seenIDs = make(map[string]bool, 32)
	}
	seen := make(map[string]bool, len(c.hits))
	for _, a := range c.hits {
		meta, ok := c.a11yMeta[a.id]
		if !ok || seen[a.id] {
			continue
		}
		seen[a.id] = true
		c.a11ySnap = append(c.a11ySnap, A11yItem{
			ID: a.id, Role: meta.role, Name: meta.name, Value: meta.value,
			Rect: a.r, Focused: c.focus == a.id, Action: "click",
		})
	}
}

// A11yTree 上一帧导出的无障碍列表（宿主 UI 线程读，返回副本）。
func (c *Ctx) A11yTree() []A11yItem {
	out := make([]A11yItem, len(c.a11ySnap))
	copy(out, c.a11ySnap)
	return out
}

// A11yHit 命中测试：返回坐标处的无障碍项（没有则 nil）。
func (c *Ctx) A11yHit(x, y float32) *A11yItem {
	for i := len(c.a11ySnap) - 1; i >= 0; i-- {
		if insideRect(c.a11ySnap[i].Rect, x, y) {
			it := c.a11ySnap[i]
			return &it
		}
	}
	return nil
}

// A11yInvoke 以程序方式激活控件（等价于点击它），下一帧生效。
func (c *Ctx) A11yInvoke(id string) bool {
	if id == "" {
		return false
	}
	for _, it := range c.a11ySnap {
		if it.ID == id {
			c.pendingInvoke = id
			return true
		}
	}
	c.pendingInvoke = id
	return true
}

// A11yEntries 把当前导出转成 ui 侧的 A11yEntry（挂到 Surface 节点上供 A11ySnapshot 递归）。
func (c *Ctx) A11yEntries() []ui.A11yEntry {
	src := c.A11yTree()
	if len(src) == 0 {
		return nil
	}
	out := make([]ui.A11yEntry, 0, len(src))
	for _, it := range src {
		out = append(out, ui.A11yEntry{
			Key: it.ID, Role: it.Role, Name: it.Name, Desc: it.Value,
			Focus: it.Focused, Rect: it.Rect, Value: it.Value,
		})
	}
	return out
}
