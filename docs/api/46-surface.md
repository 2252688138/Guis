# Surface 立即模式 CPU 绘制组件（ui.Surface）

> 业务代码每帧直接把图形画进一块 RGBA 缓冲，光栅在 CPU 完成，
> 只有真正改动过的矩形会增量上传成纹理。适合波形 / 仪表 / HUD /
> 自定义控件 / 实时可视化这类「每帧都在变」的画面。

## 1. 与 Canvas 的分工

| | `ui.Canvas`（声明式） | `ui.Surface`（立即模式） |
|---|---|---|
| 用法 | 传一组形状，形状不变就完全不重绘 | 每帧回调里按顺序调绘制 API |
| 重绘 | 形状指纹变化才重光栅 | 每帧（或每帧脏区）光栅 |
| 上传 | 整幅上传 | **只上传脏矩形** |
| 图元 | rect / roundrect / line / polyline / polygon / circle / ring / arc | 上面全部 + 路径（贝塞尔）+ 文字 + 图片 + 裁剪栈 |
| 适合 | 静态示意图、图标化看板 | 动画、实时数据、游戏 HUD、自定义控件 |

两者都走同一条「CPU 光栅 → 纹理 → `DrawImage` 合成」链路，三端（Windows / wasm / Android）无需平台代码。

## 2. 最小用法

```go
s := ui.NewSurface("wave", ui.SurfaceOptions{W: 480, H: 200, BG: "#0b1220"})
s.Animate(true) // 开启逐帧重绘（点亮高速帧泵）
s.OnFrame(func(s *ui.Surface, dt float32) {
    s.Clear("#0b1220")                        // 与背景同色 → 不放大脏区
    s.Line(0, 100, 480, 100, 1, "#334155")
    s.FillCircle(240, 100, 30, "#4c8dff")
    s.Text(8, 8, "CPU 绘制", ui.SurfaceTextStyle{Color: "#e2e8f0"})
})

root := ui.Column(ui.SurfaceNode(s, *ui.St().W(480).H(200))).St(ui.St().BgC("#0f1626"))
```

可运行示例：`go run ./cmd/surfacedemo`。

## 3. 参数与状态

```go
type SurfaceOptions struct {
    W, H int             // 逻辑尺寸（默认 320×180）
    Scale float32        // 设备像素倍率（默认 1；高 DPI 给 2 更细腻，代价是 4 倍像素）
    BG string            // 背景色：每帧开头按它擦除上一帧内容
    Persist bool         // true = 保留上一帧像素（不清屏）
    Font *text.Font      // 默认字体（空则用 App 字体缓存的 FontSize/FontWeight）
    FontSize float32     // 默认 14
    FontWeight int32     // 默认 400
    OnFrame func(s *Surface, dt float32)
}
```

常用方法：

| 方法 | 说明 |
|---|---|
| `Size()` / `DeviceSize()` | 逻辑 / 设备像素尺寸 |
| `Resize(w, h)` / `SetScale(f)` | 改尺寸（下一帧整幅重绘） |
| `SetBG(color)` / `SetFont(f)` | 改背景 / 默认字体 |
| `Animate(bool)` / `Animated()` | 是否逐帧重绘 |
| `OnFrame(fn)` | 每帧绘制回调（`dt` 为秒） |
| `BeginFrame()` / `EndFrame()` | 手动开 / 关一帧（与自动帧互斥，供事件里精确控制） |
| `Invalidate()` | 强制下一帧整幅重新上传（外部改写 `Pixels()` 后调用） |
| `Pixels()` | 直通道 RGBA（设备像素，`w*h*4`） |
| `Dirty()` / `Stats()` / `Rasters()` / `Frames()` | 诊断 |

## 4. 绘制 API（坐标一律是逻辑像素）

```go
// 清屏 / 基本图元
s.Clear(color)
s.FillRect(ui.Rect(x, y, w, h), color)
s.StrokeRect(ui.Rect(x, y, w, h), width, color)
s.FillRoundRect(ui.Rect(x, y, w, h), radius, color)
s.StrokeRoundRect(ui.Rect(x, y, w, h), radius, width, color)
s.RoundRect(ui.Rect(...), radius, width, fill, stroke)   // 先填充后描边
s.Line(x0, y0, x1, y1, width, color)
s.Polyline([]ui.SurfacePoint{{0, 0}, {10, 10}}, width, color)
s.FillPolygon([]ui.SurfacePoint{...}, color)
s.FillCircle(cx, cy, r, color)
s.StrokeCircle(cx, cy, r, width, color)
s.Ring(cx, cy, r, width, color)
s.Arc(cx, cy, r, width, a0, a1, color)   // 弧度，0 指向右侧、顺时针

// 图片（NRGBA / RGBA 零拷贝直读，其余走 image.Image）
s.Image(img, ui.Rect(0, 0, 100, 60), ui.SurfaceImageOpt{
    Src: ui.Rect(0, 0, 32, 32), // 源像素矩形（空 = 整图）
    Opacity: 0.4,               // 0 = 不透明
    Smooth: true,               // 双线性
})

// 文字：支持 \n 换行与 MaxW 折行
s.Text(12, 10, "多行文字", ui.SurfaceTextStyle{
    Font: f, Color: "#e2e8f0", MaxW: 200, LineH: 20, Align: ui.SurfaceAlignLeft,
})

// 路径（贝塞尔自动展平）
s.Path(func(p *ui.SurfacePath) {
    p.MoveTo(10, 10)
    p.QuadTo(60, 0, 110, 10)
    p.LineTo(60, 60)
    p.Close()
}, ui.SurfacePathOpt{Fill: "#4c8dff", Stroke: "#93c5fd", StrokeW: 2})

// 裁剪栈（嵌套自动求交）
s.Clip(ui.Rect(0, 0, 100, 100), func() {
    s.FillCircle(0, 0, 200, "#22c55e") // 只在裁剪区内可见
})
```

### 4.1 渐变画笔

```go
g := ui.LinearGradient(0, 0, 320, 0, ui.Stop(0, "#4c8dff"), ui.Stop(1, "#a855f7"))
restore := s.Brush(g)                      // 之后的 rect / round / circle / polygon / path / text 全按像素取色
s.FillRoundRect(ui.Rect(0, 0, 320, 120), 16, "")
restore()
s.FillRectGrad(ui.Rect(0, 0, 320, 8), ui.RadialGradient(160, 4, 160, ui.Stop(0, "#fff"), ui.Stop(1, "#000")))
```

- `LinearGradient / RadialGradient / ConicGradient` + 色标 `ui.Stop(pos, color)`（0~1，支持 `#RGB/#RRGGBB/#RRGGBBAA/主题名`）
- 渐变是**画笔状态**：设一次，所有填充图元跟随；坐标是逻辑像素，随 `Scale` 自动换算
- 便捷写法 `FillRectGrad / FillRoundRectGrad / FillCircleGrad / FillPolygonGrad / FillPathGrad`

### 4.2 软阴影 / 模糊 / 圆角裁剪

```go
s.Shadow(ui.Rect(16, 16, 220, 100), 18, 14, 0, 6, "#00000066") // 圆角、模糊半径、偏移、颜色
s.Blur(ui.Rect(0, 0, 120, 60), 2)                              // 盒式模糊（1~3 较自然）
s.ClipRound(ui.Rect(0, 0, 200, 200), 24, func() { ... })       // 圆角裁剪（抗锯齿，可与 Clip 嵌套）
```

### 4.3 坐标变换

```go
s.Push()
s.Rotate(30, 160, 90)      // 绕 (160,90) 顺时针 30°
s.Translate(12, 0)
s.FillRect(ui.Rect(120, 60, 80, 60), "#4c8dff")
s.Pop()
```

- `Push / Pop / Translate / Rotate(deg,cx,cy) / ScaleBy(sx,sy,cx,cy) / Skew / ResetTransform / Matrix`
- 轴对齐变换走矩形/圆快路径，旋转 / 斜切退化为多边形；圆在相似变换下仍是圆
- 文字**字形不旋转**（锚点跟随变换）；位图在旋转下按变换后包围盒绘制

### 4.4 离屏图层与九宫格

```go
l := s.Layer("card", 240, 96)   // 同 key 复用同一块离屏缓冲，尺寸变化自动重建
l.BeginFrame()
l.FillRoundRect(ui.Rect(0, 0, 240, 96), 14, "#111827")
l.Text(12, 14, "缓存的内容", ui.SurfaceTextStyle{Color: "#e2e8f0"})
l.EndFrame()
s.DrawLayer(l, ui.Rect(20, 20, 240, 96), ui.SurfaceImageOpt{})

s.NinePatch(img, ui.Rect(0, 0, 300, 120), ui.Inset(8, 8, 8, 8), ui.SurfaceImageOpt{})
```

### 4.5 文字测量与样式

```go
w, h := s.MeasureText("一段很长的标题", ui.SurfaceTextStyle{MaxW: 120, Ellipsis: true})
s.Text(8, 8, "一段很长的标题", ui.SurfaceTextStyle{
    Color: "#e2e8f0", MaxW: 120, Ellipsis: true, Stroke: "#000000", StrokeW: 1.5,
})
```

- `SurfaceTextStyle` 新增 `Ellipsis`（超宽截断加 …）与 `Stroke`/`StrokeW`（8 方向描边）
- `MeasureText` 与 `Text` 共用同一套排版（`\n` + `MaxW` 折行 + 省略号），返回逻辑像素

### 4.6 虚线

```go
s.SetDash(6, 4)   // 6 实 4 空（逻辑像素）
s.StrokeCircle(60, 60, 40, 2, "#38bdf8")
s.StrokeRoundRect(ui.Rect(0, 0, 120, 60), 12, 1.5, "#a855f7")
s.SetDash()       // 恢复实线
```

设置后对 `Line / Polyline / StrokeRect / StrokeRoundRect / StrokeCircle / Ring / Arc / Path` 全部生效。

### 4.7 面内交互

```go
s.OnClick(func(p ui.SurfacePoint) { ... })           // 点击（已换算为画布逻辑像素）
s.OnHover(func(p ui.SurfacePoint, inside bool) {})   // 悬停，每帧一次
s.OnDrag(func(p ui.SurfacePoint, dx, dy float32) {}) // 拖动增量
s.HitShape(func(x, y float32) bool { ... })          // 自定义命中形状
```

坐标按最近一帧实际绘制区域做比例换算；业务自己设了节点的 `OnClickAt/OnHoverAt/OnDrag` 时不会被覆盖。

### 4.8 常用控件（CPU 绘制）

```go
(&ui.SurfaceGauge{Value: 62, Max: 100, SubText: "CPU"}).Draw(s, ui.SurfacePoint{X: 80, Y: 80}, 56)
(&ui.SurfaceSparkline{Values: vals, Line: "#22d3ee", Fill: "#22d3ee33"}).Draw(s, ui.Rect(0, 0, 300, 70))
(&ui.SurfaceBars{Values: []float64{4, 7, 3, 9}, Labels: []string{"a", "b", "c", "d"}}).Draw(s, ui.Rect(0, 80, 300, 60))
(&ui.SurfaceRadar{Axes: []string{"A", "B", "C", "D", "E"}, Series: [][]float64{{3, 5, 2, 8, 6}}}).Draw(s, ui.SurfacePoint{X: 400, Y: 120}, 60)
wv := &ui.SurfaceWave{Cap: 128, Fill: "#22d3ee33"}
wv.Push(0.3)
wv.Draw(s, ui.Rect(0, 200, 600, 40))
ps := &ui.SurfaceParticles{Count: 64}
ps.Update(dt, 200, 120)
ps.Draw(s, ui.Rect(400, 0, 200, 120))
```

## 5. 性能与增量上传

> 组件库层面的整窗耗时、画布尺寸预算、平台与输入能力矩阵见 `47-softui` 的 §11 / §12。

渲染流程：`BeginFrame`（擦除上一帧内容 + 清脏区）→ `OnFrame` 绘制（每个像素改动累积脏矩形）
→ `EndFrame`（记录脏区）→ 绘制阶段只把脏矩形用 `UpdateTextureRGBA` 上传。

要点：

- **静止画面零成本**：没有绘制调用 → 无脏区 → 不光栅、不上传（`Stats().Uploads` 不增长）。
- **`Clear(BG)` 不放大脏区**：与背景同色时直接跳过（背景已由擦除保证）。
- **裁剪能省像素**：局部动画用 `Clip` 包住，脏区就是裁剪区大小。
- **细线走 Wu 步进**：`width ≤ 1.5` 的线无 `sqrt`，是波形 / 网格的主路径。

实测（Ryzen 5 3600，单核，`go test ./ui/ -bench BenchmarkSurface`）：

| 场景（1920×1080） | 单帧耗时 |
|---|---|
| 纯清屏 | ≈ 1.1 ms |
| 波形 HUD：2000 条 30px 细线 + 100 字形 | ≈ 5.0 ms |
| 局部 200×200 动画（脏矩形增量） | ≈ 0.25 ms |
| 静止画面（无绘制） | ≈ 0.0001 ms（只剩计数器） |
| 极端压力：2000 条贯穿全屏的 1px 线 | ≈ 75 ms（约 2.2M 像素覆盖，属逐像素混合的物理上限） |

> 结论：1080p 下「几十~几千个图元 + 上百字的实时画面」在 1~6 ms/帧，60fps 有余量；
> 需要每帧重绘整屏上百万像素（全屏视频级填充、数万条线段）时应当改用 `game` 包的
> GPU 路径（`docs/api/65-gpu-large-game.md`）或降低重绘面积。

## 6. 限制与约定

- 绘制 API 只在 UI 协程（绘制阶段 / 事件回调）调用；其他 goroutine 改状态后调
  `ui.RequestRedraw()` 请求重绘。
- 文字：彩色 Emoji 字形本期不画（占位推进，不报错）；字体请用 `ui` 主题字体或
  `text.NewFont` 显式给。
- 路径：多条子路径各自独立填充，不支持「挖洞」语义。
- 元素超出画布尺寸时按纹理拉伸（`Style.Width/Height` 与画布尺寸不一致时）。
- 旋转 / 斜切变换下的位图按变换后包围盒贴图（不旋转像素）；文字字形不旋转，仅锚点跟随。
- `Clip` 与 `ClipRound` 都按轴对齐矩形定义（变换只影响被裁内容，不影响裁剪区）。
- `Blur` 是盒式模糊，半径大于 3 会出现块状感。

## 7. 局部重绘（InvalidateRect 式能力）

默认每个帧周期都按「整幅」处理：擦除上一帧脏区、绘制、上传。画面只有一小块在变时（波形游标、
光标闪烁、小面板数字），整幅光栅与整幅上传都是浪费。局部失效把这三步都收敛到业务声明的矩形。

```go
st := ui.NewSurface("hud", ui.SurfaceOptions{W: 640, H: 360, BG: "#0b1220", Persist: true})

// 方式一：帧开始前由回调决定本帧脏区（推荐，动画状态里现成能算出位置）
st.OnInvalidate(func(s *ui.Surface, dt float32) (x, y, w, h float32, ok bool) {
    if !moving { return 0, 0, 0, 0, false } // 整幅帧
    return cursorX - 12, cursorY - 12, 24, 24, true
})
st.OnFrame(func(s *ui.Surface, dt float32) {
    drawScene(s) // 照常按整幅逻辑绘制，框架只光栅脏区
})

// 方式二：在帧回调里登记「下一帧」的脏区（多次调用取并集）
st.OnFrame(func(s *ui.Surface, dt float32) {
    drawScene(s)
    st.InvalidateRect(x, y, w, h)
})
```

语义与注意事项：

- 局部帧只擦除脏区（覆盖成 `BG`）、把裁剪压到脏区、只上传脏区；区域外像素保持上一帧。
- 业务仍按整幅逻辑绘制即可 —— 脏区外的图元不会产生像素写入，`roundFill`/`strokeRound`/`fillPath`
  等循环也会先与裁剪求交，省下的不只是带宽还有 SDF 计算。
- 只想画变化部分（不清背景）：配 `Persist: true`，局部帧不再擦除脏区，由业务自己覆盖。
- `Invalidating()` 可在绘制中查询本帧是否局部帧；`InvalidateRegion()` 取本帧脏区（逻辑像素）。
- 局部帧之后回到整幅帧时会整幅擦除一次（`tailHold`），避免半透明叠影逐帧累积。
- `Resize` / `SetScale` / `InvalidateAll` 清除失效状态。
- `SkipFrame()` 让本帧零成本（不擦、不裁可见、不上传），但会把裁剪压成**空区域**：用它做业务限帧时，
  必须保证放行帧真的会调用绘制，否则会出现「裁剪空 → 不绘制 → 时间不推进 → 一直跳过」的冻结。
  限帧更稳的写法是在 `OnInvalidate` 里返回「整幅帧」并在帧回调里提前 return（配 `Persist` 即零成本）。

性能参考（Ryzen 5 3600，1166×766 整窗 CPU 光栅）：`roundFill` 改为「直边批量填 + 四角 SDF」后
圆角卡片填充快约 3 倍；`strokeRound` 逐行收敛到左右竖带；`discMask`（圆/环/弧）按行用半弦长收窄
x 范围、圆环内孔整段跳过，每行只算一次 `sqrt`；`blendFast` 预解析画笔颜色（`setPaint`），像素
循环内省掉三次 `clamp8`，遇渐变/圆角裁剪自动回落完整 `blend`。带局部失效的小区域动画单帧从
16.8ms 降到 5.6ms，端到端单核占用 27.1% → 9.4%（ui 包基准：1080p HUD 5.0ms → 4.23ms、
200×200 增量 0.25ms → 0.196ms、纯清屏 1.22ms）。

### 限帧 + 局部失效的相位坑（实测踩过）

`OnInvalidate` 在 `beginFrame` 里执行，**早于**帧回调里的 `a.t += dt`。若限帧判断在
`OnInvalidate` 与帧回调里用同一个阈值 `a.t-a.lastDraw < 1/fpsCap`，两处会差一个 `dt`：
96Hz 帧泵、12fps 限帧下 `8*dt` 恰好等于 `1/12`，于是 `OnInvalidate` 永远差那么一点点而判定
「本帧不画」——局部帧一次都不会生效（表现为局部帧计数恒为 0、单帧耗时等于整幅）。

正确写法：`OnInvalidate` 侧阈值留 20ms 余量（`< 1/fpsCap - 0.02`），并让「放行」的结果传给帧回调，
避免帧回调再按自己的阈值把这一帧拦掉（否则会出现「擦了脏区又没画」的白擦白上传）：

```go
// OnInvalidate 里
if a.t-a.lastDraw < 1/a.fpsCap-0.02 { a.paintNow = false; return 0,0,0,0,false }
a.paintNow = true
return body.X, body.Y, body.W, body.H, true

// 帧回调里
if !a.paintNow && a.t-a.lastDraw < 1/a.fpsCap { return }
a.paintNow = false
drawAll()
```

实测（galleryCPU，12fps 限帧）：加了这个对齐后动画页 `rasters` 从 24 次/秒降到 12 次/秒
（白擦消失），图表页端到端单核占用 16.4% → 10.9%。


