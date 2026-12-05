# softui 纯 CPU 组件库（ui/softui）

> `ui` 包里的控件是节点树 + 顶点合成（WGL / WebGL / GLES）；
> `ui/softui` 把同一批控件用 **CPU 逐像素光栅**画在一块 `ui.Surface` 上，
> 零顶点、零着色器，框架只把脏矩形当纹理贴上去。适合无 GPU / 弱 GPU 环境、
> 内嵌小窗、安卓低端机、wasm，以及「整窗只有一张画布」的仪表盘式界面。

可运行示例：`go run ./cmd/softuidemo`（`-png out.png` 可离屏渲染一帧导出 PNG）。

## 1. 与 GPU 控件的关系

| | `ui` 包控件（GPU 路线） | `softui` 控件（CPU 路线） |
|---|---|---|
| 绘制 | 每帧节点树 → 顶点 → 着色器 | 每帧直接在 RGBA 缓冲上光栅 |
| 状态 | 状态按 `Key` 存在包级 map | 全部状态在 `*softui.Ctx` 里 |
| 交互 | 节点级事件（`OnClick` 等） | 立即模式命中区（绘制顺序即 z 序） |
| 上传 | 整帧合成 | 只上传脏矩形 |
| 适合 | 常规桌面窗口、复杂布局 | 看板 / HUD / 无 GPU 环境、单画布界面 |

两套可以混用：`softui` 画出来的只是普通 `ui.Surface`，既能单独铺满窗口，
也能塞进节点树里当一块自定义区域。

## 2. 最小用法

```go
surf := ui.NewSurface("dash", ui.SurfaceOptions{W: 1024, H: 640, Scale: ui.UIScale()})
c := softui.New(surf, softui.Dark()) // 构造一次，长期持有

// 绘制必须挂在 Surface 自己的帧回调里：框架渲染 Surface 时会先 BeginFrame、
// 调 OnFrame、再 EndFrame 并上传脏矩形。若在 view() 里手动 BeginFrame/draw/EndFrame，
// 会和内部帧边界抢缓冲 —— 现象是窗口一片空白，只剩 Surface 底色。
surf.OnFrame(func(s *ui.Surface, dt float32) {
    w, h := s.Size()
    c.SetPalette(softui.Dark())
    c.BeginFrame(dt)
    c.S.FillRect(ui.Rect(0, 0, float32(w), float32(h)), c.Pal.BG) // 显式铺底
    if c.Button("save", ui.Rect(24, 24, 96, 32), "保存", softui.Primary) {
        // …
    }
    c.EndFrame()
})
surf.Animate(true) // 帧泵常开；纯静态界面可按交互临时开关

ui.SetEntry(func() (ui.Options, func() *ui.Node) {
    return ui.Options{Title: "看板", Width: 1024, Height: 640}, func() *ui.Node {
        w, h := ui.ViewportW(), ui.ViewportH()
        if cw, ch := surf.Size(); cw != int(w) || ch != int(h) {
            surf.Resize(int(w), int(h))
        }
        node := ui.SurfaceNode(surf, *ui.St().W(w).H(h))
        node.OnHoverAt = func(x, y float32) { c.OnPointerMove(x, y, true); ui.RequestRedraw() }
        node.OnClickAt = func(x, y float32) { c.OnPointerDown(x, y); c.OnPointerUp(x, y); ui.RequestRedraw() }
        node.OnDrag = func(x, y float32) {
            if !c.Down() {
                c.OnPointerDown(x, y) // 首帧拖动补一次按下，滑块/滚动条才拿得到 active
            }
            c.OnPointerMove(x, y, true)
            ui.RequestRedraw()
        }
        node.OnScroll = func(dy float32) { c.OnWheel(dy); ui.RequestRedraw() }
        return node
    }
})
ui.Main()
```

## 3. 立即模式与命中规则

- 控件每次绘制时把矩形登记进命中区栈（`c.area`），命中判定用**上一帧**的栈：
  按下时倒查最后一个命中项，即最上层控件（绘制顺序即 z 序，与冒泡规则一致）。
- 因此点击需要两帧才会反馈：第一帧结算 `down/up`，第二帧派发到具体控件。
  这与 Dear ImGui 等立即模式 GUI 的通行做法一致。
- `Ctx` 保存所有跨帧状态：命中区、按下/拖动中的 ID、焦点、输入框编辑状态、
  滚动偏移、字体缓存。界面函数本身可以完全无状态（状态放业务结构体里）。

## 4. 上下文 API

| 方法 | 说明 |
| --- | --- |
| `New(s *ui.Surface, pal ...Palette) *Ctx` | 建上下文（不给 Palette 用深色） |
| `SetPalette(p Palette)` | 切主题（同步画布 BG） |
| `BeginFrame(dt float32)` / `EndFrame()` | 帧边界：结算输入、重置命中区、清理键盘队列 |
| `OnPointerMove(x, y, inside)` | 鼠标移动 / 悬停 |
| `OnPointerDown(x, y)` / `OnPointerUp(x, y)` | 按下 / 抬起（位移 < 4px 视为点击） |
| `OnWheel(dy float32)` | 滚轮（表格、列表用） |
| `OnKey(KeyEvent)` / `OnInput(s string)` | 键盘事件 / 粘贴、输入法上屏 |
| `FocusOn(id)` / `Focus()` | 指定 / 读取焦点控件 |
| `Down()` / `Dragging()` / `Active()` / `Hot()` | 输入状态查询（自绘拖动首帧补按下用） |
| `Measure / Text / TextMid / TextRight / TextIn / TextWrap` | 文本绘制与测量（字体按字号缓存） |

`KeyEvent{Key, Rune, Ctrl, Shift}` 的 `Key` 取：`backspace` `delete` `left` `right`
`home` `end` `enter` `esc`。

## 5. 控件清单

基础控件（`basic.go`）：

| 控件 | 签名 | 返回 |
| --- | --- | --- |
| 按钮 | `Button(id string, r RectF, label string, kind ButtonKind) bool` | 本帧被点击 |
| 图标按钮 | `IconButton(id string, r RectF, glyph string, active bool) bool` | 本帧被点击 |
| 开关 | `Switch(id string, x, y float32, on *bool) bool` | 被切换 |
| 开关行 | `SwitchRow(id, title, sub string, r RectF, on *bool) bool` | 被切换 |
| 复选 | `Checkbox(id, label string, x, y float32, on *bool) bool` | 被切换 |
| 单选 | `Radio(id, label string, x, y float32, sel *int, idx int) bool` | 被选中 |
| 滑块 | `Slider(id string, r RectF, v *float32, lo, hi float32) bool` | 值变化 |
| 分段 | `Segmented(id string, r RectF, items []string, cur *int) bool` | 选中变化 |
| 进度 | `Progress(r RectF, v float32, color string, striped bool)` | — |
| 加载圈 | `Spinner(r RectF, color string)` | — |
| 徽章 | `Badge(x, y float32, text, color string) float32` | 占宽 |
| 标签 | `Tag(id, label string, x, y float32, close bool) (w, clicked, closed)` | — |
| 头像 | `Avatar(cx, cy, rad float32, initial, color string)` | — |
| 分隔线 | `Divider(r RectF)` | — |
| 卡片 | `Card(r RectF, title, sub string) RectF` | 内容区矩形 |
| 滚动条 | `Scrollbar(id string, track RectF, off, total, view float32) float32` | 拖动后偏移 |
| 轻提示 | `Toast(r RectF, text string)` | — |

输入与数据（`input.go` / `data.go`）：

| 控件 | 签名 | 返回 |
| --- | --- | --- |
| 输入框 | `Input(id string, r RectF, text *string, placeholder string) bool` | 值变化 / 回车提交 |
| 表格 | `Table(id string, r RectF, cols []Column, rows [][]string, sel *int) int` | 点击行号（-1 无） |
| 页签 | `Tabs(id string, r RectF, items []string, cur *int) bool` | 选中变化 |
| 列表 | `List(id string, r RectF, items []string, sel *int) bool` | 选中变化 |
| 侧栏导航 | `NavList(id string, r RectF, items []NavItem, cur *int) bool` | 选中变化 |
| 统计卡 | `Stat(r RectF, label, value, delta string, up bool)` | — |
| 键值表 | `KV(r RectF, rows [][2]string) float32` | 占用高度 |

图表（`charts.go`）：

| 图表 | 签名 |
| --- | --- |
| 折线 | `LineChart(r RectF, series [][]float32, colors []string)` |
| 柱状 | `BarChart(r RectF, vals []float32, labels []string, color string)` |
| 环形 | `Donut(cx, cy, rad, width float32, parts []float32, colors []string)` |
| 迷你走势 | `Sparkline(r RectF, vals []float32, color string)` |

`ui` 自带的 `SurfaceSparkline / SurfaceBars / SurfaceGauge / SurfaceRadar / SurfaceWave /
SurfaceParticles` 也能直接画在同一块 Surface 上（同源的 CPU 组件，见 `46-surface.md`）。

## 6. 主题

```go
c := softui.New(surf, softui.Light()) // 或用 softui.Dark()
c.SetPalette(softui.Dark())           // 运行时切换

// 自定义：复制一套再改
p := softui.Dark()
p.Accent = "#ff7a18"
c.SetPalette(p)
```

`Palette` 字段：`BG / Panel / Card / Border / Ink / InkSub / Muted / Accent / Accent2 /
OK / Warn / Danger / Selection / Shadow`，全部是 `ui.Surface` 认识的字符串色值
（`#RGB` / `#RRGGBB` / `rgb()` / `rgba()`）。辅助函数 `Palette.Fade(color, alpha)`
用于 hover 底色、轨道底色。

## 7. 键盘与文本输入

```go
node.OnChar = func(r rune) { c.OnKey(softui.KeyEvent{Rune: r}); ui.RequestRedraw() }
node.OnKey = func(vk uint32) { // 虚拟键码 → 按键名
    switch vk {
    case 8:  c.OnKey(softui.KeyEvent{Key: "backspace"})
    case 13: c.OnKey(softui.KeyEvent{Key: "enter"})
    case 37: c.OnKey(softui.KeyEvent{Key: "left"})
    case 39: c.OnKey(softui.KeyEvent{Key: "right"})
    }
    ui.RequestRedraw()
}
c.OnInput("粘贴的文字") // 剪贴板 / 输入法上屏
```

`OnChar` / `OnKey` 只有获得键盘焦点的节点才收得到，所以需要让 Surface 节点拿到焦点
（demo 里用 `ui.SetFocus("softui-demo")` 保持焦点）。点击控件时 `Ctx` 会自动把焦点
切到被点的 ID 上，输入框即可开始编辑。

## 8. 性能建议

- **显式铺底**：`c.S.FillRect(ui.Rect(0, 0, w, h), c.Pal.BG)` 比依赖 `Surface` 的初始
  BG 更稳；`Surface` 内部按 `bytes.Equal` 比对，内容没变的那一行不会标脏。
- **静止不重绘**：只在事件回调里 `ui.RequestRedraw()`；有加载圈 / 光标闪烁等动画时才
  持续请求下一帧。
- **悬停节流**：`OnHoverAt` 每帧都会回调，坐标没变就不要请求重绘（demo 里比对上次坐标）。
- **大列表**：`Table` / `List` 自带滚轮滚动与裁剪，行数上千时也只画视口内的行。

## 9. 接入已有应用（galleryCPU 的做法）

`cmd/galleryCPU/pages_softui.go` 是「在已有 CPU 自绘应用里接 softui」的完整范例：

1. 页面函数与其它页同签名：`func (a *app) pageSoftUI(p pal, c ui.RectF)`，在
   `draw()` 的 switch 里加一个 `case` 即可（见 `cmd/galleryCPU/main.go`）。
2. 上下文懒创建并同步主题：`a.soft = softui.New(a.surf, softPal(p))`，之后每帧
   `SetPalette` 保证深浅切换即时生效。
3. 把应用已有的鼠标事件转发进上下文（`softMove` / `softClick` / `softDrag`）：
   只转发坐标，不需要额外命中判断——softui 自己维护命中区栈，页面外的点击不命中
   任何 softui 控件，因此与宿主自己的命中区互不干扰。
4. 页面每帧 `BeginFrame(dt)` → 画控件 → `EndFrame()`；布局仍由业务代码按矩形摆放。

## 10. 验证

```bash
go test ./ui/softui/                                  # 渲染 / 点击 / 拖动 / 输入 / 滚动 / 主题
go test ./cmd/galleryCPU/ -run TestSoftUIPageRenders   # 第 7 页离屏渲染回归（SAVE_SHOT=1 可落 PNG）
go run ./cmd/softuidemo -png out.png                  # 离屏渲染整页，肉眼或逐像素回归
set GALLERYCPU_PAGE=6 && go run ./cmd/galleryCPU       # 直接打开 galleryCPU 的「组件库」页
```
