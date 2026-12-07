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
- `softui.Ctx` 保存所有跨帧状态：命中区、按下/拖动中的 ID、焦点、输入框编辑状态、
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
（demo 里用 `ui.SetFocus("softui-demo")` 保持焦点）。点击控件时 `softui.Ctx` 会自动把焦点
切到被点的 ID 上，输入框即可开始编辑。

## 8. 性能建议

- **显式铺底**：`c.S.FillRect(ui.Rect(0, 0, w, h), c.Pal.BG)` 比依赖 `Surface` 的初始
  BG 更稳；`Surface` 内部按 `bytes.Equal` 比对，内容没变的那一行不会标脏。
- **静止不重绘**：只在事件回调里 `ui.RequestRedraw()`；有加载圈 / 光标闪烁等动画时才
  持续请求下一帧。
- **悬停节流**：`OnHoverAt` 每帧都会回调，坐标没变就不要请求重绘（demo 里比对上次坐标）。
- **大列表**：`Table` / `List` 自带滚轮滚动与裁剪，行数上千时也只画视口内的行。
- **先看实测再调参**：光栅单价、整窗耗时、各尺寸画布的建议见 §11。

## 9. 接入已有应用（galleryCPU 的做法）

`cmd/galleryCPU/pages_softui.go` 是「在已有 CPU 自绘应用里接 softui」的完整范例：

1. 页面函数与其它页同签名：`func (a *app) pageSoftUI(p pal, c ui.RectF)`，在
   `draw()` 的 switch 里加一个 `case` 即可（见 `cmd/galleryCPU/main.go`）。
2. 上下文懒创建并同步主题：`a.soft = softui.New(a.surf, softPal(p))`，之后每帧
   `Ctx.SetPalette` 保证深浅切换即时生效。
3. 把应用已有的鼠标事件转发进上下文（`softMove` / `softClick` / `softDrag`）：
   只转发坐标，不需要额外命中判断——softui 自己维护命中区栈，页面外的点击不命中
   任何 softui 控件，因此与宿主自己的命中区互不干扰。
4. 页面每帧 `BeginFrame(dt)` → 画控件 → `EndFrame()`；布局仍由业务代码按矩形摆放。

## 10. 整窗 CPU 界面（galleryCPU）

`ui.Surface` 最典型的用法不是「嵌一个小画布」，而是**整窗只有一张画布**：标题栏、侧栏、滚动条、卡片、图表、终端、编辑器全部由 CPU 逐像素画出来。`cmd/galleryCPU` 就是这个形态的完整示例，与 GPU 版 `cmd/gallery` 一一对应 14 个页面：

```bash
go run ./cmd/galleryCPU                        # 完整界面
go run ./cmd/galleryCPU --case code            # 直进某一页
GALLERYCPU_PAGE=13 go run ./cmd/galleryCPU     # 环境变量写法，优先级更高
```

页面 ID：`basic` `form` `list` `media` `layout` `charts` `anim` `text` `system` `office` `icons` `code` `net` `term`。

| 层 | 实现方式 |
|---|---|
| 标题栏 / 侧栏 / 状态栏 | 只在整幅帧重画；局部帧与滚动时保持上一帧像素 |
| 页面内容 | 滚轮只写 `scrollTarget`，`stepScroll` 逐帧指数缓动到 `scrollY`，绘制时整体平移 |
| 右侧滚动条 | 轨道 / 滑块自绘，支持悬停高亮、拖滑块跟手、点轨道翻一屏 |
| 局部帧 | 滚动 / 动画期间 `OnInvalidate` 只返回内容区矩形，标题栏与侧栏整块跳过光栅与上传 |
| 控件 | 全部来自 `ui/softui`（按钮 / 表格 / 图表，以及 CPU 版 `Terminal` 与 `CodeEditor`） |

三个必守约定：

1. **每帧开头显式铺底**：`Persist: true` 时 `Surface` 不自动清屏，而局部帧只擦脏区，所以整幅帧里必须先 `s.Clear(bg)`（否则未画到的区域是纯黑 `(0,0,0)`）。
2. **静止就停帧**：无脏区、无动画时不要再请求下一帧；已有输入时再打开 `Animate(true)` 并 `Invalidate()`。galleryCPU 静止时的光栅帧数是 **0**。
3. **静态内容不进局部帧**：局部帧里命中区沿用上一帧的登记结果（`Invalidating()` 为真时不要重复登记），否则命中会越积越多。

## 11. 性能：实测数据与预算

> 实测环境：Ryzen 5 3600（6C/12T）、Windows 11、Go 1.26、单线程光栅。
> 数字全部可由下面两条命令复跑，不做美化。

```bash
go test ./ui -bench Surface -benchtime 40x            # 光栅底层（1920×1080 画布）
go test ./cmd/galleryCPU -bench GCPU -benchtime 40x   # 整窗界面（1166×766）
```

### 11.1 光栅底层（1920×1080 = 2.07M 像素）

| 基准 | 场景 | 耗时/帧 |
|---|---|---|
| `BenchmarkSurfaceStatic` | 静止（无绘制调用、无脏区） | **75 ns**（几乎零成本） |
| `BenchmarkSurfaceIncremental` | 只在 200×200 区域重绘 + 增量上传 | **0.18 ms** |
| `BenchmarkSurfaceClearOnly` | 整幅不透明填充 | **2.5 ms**（≈ 1.2 ns/像素） |
| `BenchmarkSurfaceHUD` | 2000 条 30px 短线 + 100 字形 | **7.0 ms** |
| `BenchmarkSurfaceScene` | 2000 条贯穿全屏的 1px 斜线（≈ 2.2M 像素覆盖）+ 10 行文本 | **75 ms**（压力上限，不是真实界面） |

### 11.2 整窗界面（galleryCPU，1166×766 = 0.89M 像素）

| 页面 | 整幅重绘 | 局部帧 |
|---|---|---|
| 动画页（粒子 / 波形） | 14.0 ms | 12.0 ms |
| 图表页 | 13.1 ms | — |
| 基础控件页 | 14.0 ms | — |

### 11.3 预算怎么估

单帧成本 ≈ **脏区像素 × 单价**；单价按场景拉开一个数量级：

| 场景 | 单价 |
|---|---|
| 纯色 / 圆角矩形填充 | ≈ 1.2 ns/像素 |
| 真实控件页（文字 + 描边 + 圆角 + 阴影） | ≈ 15 ns/像素 |

| 画布尺寸 | 整幅重绘可否接受 | 建议 |
|---|---|---|
| ≤ 800×600 | 可以（≈ 2~5 ms） | 直接整幅重绘 |
| 1166×766 | 勉强（13~14 ms） | 局部失效 + 静止停帧，或只重绘变化块 |
| 1920×1080 | 不行 | 必须 `InvalidateRect` 局部帧 / 缩小画布 |
| 2560+ / 4K | 不要 | 只有局部帧可行 |

### 11.4 库里已有的优化（业务代码无需额外做）

| 手段 | 效果 |
|---|---|
| 静止零成本 | 无脏区且非动画时跳过整帧回调与光栅（75 ns） |
| 局部失效 `InvalidateRect` / `OnInvalidate` / `SkipFrame` | 1080p 只重绘 200×200：75 ms 级场景降到 0.18 ms |
| 脏矩形增量上传 | 只传变化区，不再整幅 `glTexSubImage2D` |
| 圆角快路径 | 直边批量 `fillRect` + 只对 4 个 `rad×rad` 角块算 SDF |
| 描边按行收敛 | 圆角描边只在左右两条竖带逐像素 |
| 阴影内区快填 | `shadowRound` 对距边界超过 blur 的腰身一次铺满 |
| 字形缓存 | 字号按 1/4 像素量化缓存 `text.Font`，字形走图集复用 |
| 悬停 2px 阈值 | 亚像素抖动不再每帧把脏区点亮（否则静止也满帧重绘） |
| 滚动目标值 + 缓动 | 滚轮事件密度与帧率解耦，滚动期间帧率上限抬到 60fps |

### 11.5 反面清单（实测最容易踩的）

- 每帧 `Clear` + 几十层半透明叠画：越叠越慢，而且永远没法局部失效。
- 在 `OnHoverAt` 里无条件请求重绘：鼠标停在窗口上就满帧。
- `Scale = 2` 的大画布：像素量 ×4，成本同比例上升。
- 把整窗 CPU 画布塞进 4K 窗口还整幅重绘。

## 12. 平台与能力支持

### 12.1 平台

`ui/surface*.go` 与 `ui/softui/*` 都是**纯 Go、无平台构建标签**，同一份代码在所有后端上跑；后端只负责把 Surface 的脏矩形当纹理贴上去。

| 平台 | 后端 | 状态 |
|---|---|---|
| Windows | WGL（OpenGL） | 已验证（galleryCPU / softuidemo 的日常开发环境） |
| 浏览器 | WebGL2 / WebGL1 | 已验证可编译：`GOOS=js GOARCH=wasm go build ./ui/softui ./cmd/softuidemo` 通过 |
| Linux | GLX / X11 | 复用同一套 Surface 代码（未逐一验证） |
| Android | EGL / GLES3 | 需 cgo + NDK（框架既有前提；`CGO_ENABLED=0` 会因 `internal/android` 的构建约束被排除，与 softui 无关） |
| macOS / iOS | 各自后端 | 复用同一套 Surface 代码（未验证） |

### 12.2 输入能力

| 能力 | 接入方式 | 备注 |
|---|---|---|
| 鼠标 | `Node.OnClickAt` / `OnHoverAt` / `OnDrag` → `Ctx.OnPointerDown` / `Ctx.OnPointerMove` / `Ctx.OnPointerUp` | 命中区「上一帧登记、本帧倒查最上层」，绘制顺序即 z 序 |
| 触摸 | 同上（安卓触摸走节点的 `OnTouch` / `OnDrag`） | 手指拖动可直接驱动 softui 指针 |
| 滚轮 | `Node.OnScroll` → `Ctx.OnWheel(dy)` | 正数向上；`Table` / `List` / `Terminal` / `CodeEditor` 各自维护内部偏移 |
| 键盘 | `App.SetOnChar` / `App.SetOnTextInput` → `Ctx.OnKey(KeyEvent)` | Surface 节点不参与节点焦点，必须走全局字符回调（见 §7） |
| 输入法 | `Ctx.SetComposing` + `Ctx.SetTextInputRect`（宿主经 `softui.IMEHost` 转 `App.SetTextInputRect`） | 组字预览画在光标处并带下划线；候选框定位在 win32（ImmSetCompositionWindow），其它平台用内嵌候选条 `SetCandidates` 兜底 |
| 键盘焦点 | `Ctx.OnKey` + 内建 Tab 链（`SkipFocus` / `OwnTab` / `FocusNext`） | 焦点环只在键盘操作后显示；输入框不吞 Tab，编辑器 / 终端声明 `OwnTab` 自己吃 |
| 剪贴板 / 拖放 | `ui.ClipboardText` / `ClipboardSetText`、`Node.OnDrop` | 组件库本身不含剪贴板，由宿主接；wasm 端读剪贴板为空，只能写 |

### 12.3 视觉与文字

- **DPI / 缩放**：`SurfaceOptions.Scale` 是设备像素倍率（逻辑尺寸 × Scale = 缓冲像素），默认取 `ui.UIScale()`。GPU 路线的整帧 SSAA 不参与 Surface，需要更细腻就调 Scale，成本按 Scale² 增长。
- **绘制能力**：矩形 / 圆角 / 圆 / 弧 / 路径 / 多边形 / 描边 / 虚线 / 线性与径向渐变 / 软阴影 / 模糊 / 圆角裁剪 / 坐标变换 / 离屏图层 / 九宫格 / 内嵌图片（完整清单见 `46-surface`）。
- **文字**：走 `internal/text`（opentype 光栅 + 图集），`SurfaceTextStyle` 支持字号、字重、颜色、对齐与截断；彩色 emoji 依赖传入的字体。
- **主题**：`softui.Palette` 对应 `ui` 的主题 token，`Ctx.SetPalette` 可即时切换深浅；终端 / 编辑器配色分别对齐 xterm 主题与 `ui.DarkCodeTheme`。

### 12.4 不支持 / 需要自己补

| 项 | 现状 |
|---|---|
| GPU 加速 | 仍无 GPU 路线；但**大图块光栅已支持按行分给多核**：`Surface.SetParallelRaster(true)`（默认关，结果与串行逐字节一致，见 `TestParallelRasterMatchesSerial`）。其余绘制命令仍是单线程，`Surface` 本身非并发安全 |
| 硬件合成 | 没有（无 GPU 上下文）。半透明叠层越多越慢，靠脏区与提前合图 |
| 系统无障碍语义 | 组件库侧**已补齐**：每帧导出 `Ctx.A11yTree()`（role / name / value / rect / focused / action），`Ctx.A11yHit(x,y)` 命中、`Ctx.A11yInvoke(id)` 程序化激活；挂到画布节点 `node.SetA11yChildren(...)` 后 `ui.A11ySnapshot()` 能读到 Surface 的内部控件。**仍未做**：Windows IAccessible/UIA、Linux AT-SPI 等系统级 Provider（要平台层写 COM/DBus），读屏软件暂时还拿不到 |
| Tab 焦点链 | **已内建**。顺序取自上一帧命中区（= 绘制顺序），`Tab` / `Shift+Tab` 循环、`Esc` 清焦点、`Enter` / 空格 等价点击焦点控件；焦点环只在键盘操作后显示。API：`Ctx.SetFocusable` 语义由命中区自动生效，`Ctx.SkipFocus(id)` 排除、`Ctx.OwnTab(id)` 声明自己吃 Tab、`Ctx.FocusNext/FocusPrev`、`Ctx.FocusID()`、`Ctx.FocusRing(r)`、`Ctx.KeyboardNav()` |
| 系统级 IME 候选框 | 定位**已接线**：输入框 / 终端 / 编辑器聚焦时每帧 `Ctx.SetTextInputRect(r)`，宿主实现 `softui.IMEHost` 转 `App.SetTextInputRect` → win32 `ImmSetCompositionWindow`。非 win32 或没接宿主时用内嵌候选条兜底：`Ctx.SetCandidates([]string)` + `Ctx.SetOnCandidatePick(func(int))`，自绘浮层、可点选、参与 a11y 导出 |
| 原生滚动条 / 菜单 / 文件对话框 | 菜单走自绘（跨平台一致）：`Ctx.PopupMenu(id, anchor, items, &open, onPick)`；文件对话框是薄封装：`softui.PickFile` / `PickFiles` / `SaveFile` / `PickFolder`（内部走 `ui.OpenFileDialog` 等，平台不支持时返回空/false，不 panic） |

### 12.5 焦点链 / 输入法 / 无障碍 接入清单

```go
// 1) 焦点链：默认所有登记了命中区的控件都在链上，装饰性区域要排除
c.SkipFocus("deco")
c.OwnTab("editor")          // 自绘控件自己消费 Tab（编辑器缩进）
c.FocusNext()               // 也可以程序化移动
if c.KeyboardNav() { ... }  // 焦点环是否该显示

// 2) 输入法：宿主实现 IMEHost（逻辑像素）
type imeBridge struct{ app *ui.App }
func (b imeBridge) SetTextInputRect(x, y, w, h float32) { b.app.SetTextInputRect(x, y, w, h) }
c.SetIMEHost(imeBridge{a})
c.SetCandidates([]string{"你好", "尼号"})   // 非 win32 兜底候选条
c.SetOnCandidatePick(func(i int) { ... })

// 3) 无障碍：内置控件已自动登记；自定义控件补一句
c.A11y("my-btn", ui.A11yButton, "自定义按钮", "")
for _, it := range c.A11yTree() { fmt.Println(it.Role, it.Name, it.Rect) }
c.A11yInvoke("my-btn")      // 等价于点击（下一帧生效）
```

Surface 面板挂 a11y 子项（`cmd/galleryCPU/main.go` 已示范）：

```go
node := ui.SurfaceNode(surf, *ui.St().W(w).H(h))
node.SetA11yChildren(func() []ui.A11yEntry { return g.soft.A11yEntries() })
```

## 13. 验证

```bash
go test ./ui/softui/                                  # 渲染 / 点击 / 拖动 / 输入 / 滚动 / 主题
go test ./cmd/galleryCPU/ -run TestSoftUIPageRenders   # 第 7 页离屏渲染回归（SAVE_SHOT=1 可落 PNG）
go run ./cmd/softuidemo -png out.png                  # 离屏渲染整页，肉眼或逐像素回归
set GALLERYCPU_PAGE=6 && go run ./cmd/galleryCPU       # 直接打开 galleryCPU 的「组件库」页
```
