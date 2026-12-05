<!-- group: 数据展示 -->
# 3D 图表 · Chart3D（柱状 / 曲面 / 散点 / 折线）

`ui.Chart3D` 把矩阵数据画成立体图：纯 Go 软件光栅 + 透视投影 + 画家算法 + Lambert 光照，
不依赖 GPU、不依赖 cgo，桌面 / wasm / 安卓同一套代码。

> 与 3D 游戏引擎的区别：需要「每帧渲染的场景 / 模型 / 物理」用 `game` 包 + `ui.Viewport3D`（见 63-3d-game.md）；
> 只要「立体数据图」用 `ui.Chart3D`——它就是普通 UI 组件，数据驱动、按需重光栅。

## 1. 三条铁律

1. `*Chart3D` 由**业务持有**（放 `var` 或结构体里），不要每帧 `NewChart3D`；
2. 数据 / 视角变了改字段并 `ui.RequestRedraw()`；
3. 节点默认 420×320，高度可用 `St().H(...)` 覆盖。

```go
var sales3d = func() *ui.Chart3D {
    c := ui.NewChart3D(ui.Chart3DBars, []string{"Q1", "Q2", "Q3", "Q4"},
        ui.Series{Name: "华东", Color: "#4c8dff", Values: []float64{42, 55, 61, 70}},
        ui.Series{Name: "华南", Color: "#28c76f", Values: []float64{31, 40, 52, 48}},
    )
    c.Title = "区域销售额"
    c.Interactive = true // 拖动旋转 + 滚轮缩放 + 点击拾取
    c.OnPick = func(row, col int) { /* row 系列 / col 列 */ }
    return c
}()

ui.Chart3DView("sales3d", sales3d).St(ui.St().H(340))
```

## 2. 四种图形

| 类型 | 常量 | 数据形态 | 说明 |
| --- | --- | --- | --- |
| 3D 柱状 | `ui.Chart3DBars` | 矩阵 | 每格一根长方体，顶面提亮、侧面受光，自动背面剔除 |
| 3D 曲面 | `ui.Chart3DSurface` | 矩阵（≥2×2） | 单元格抬升成两个三角形，按高度在深 / 浅基色间渐变；数据不足 2×2 时降级为散点 |
| 3D 散点 | `ui.Chart3DScatter` | 矩阵 | 每值一个空间点，半径随深度缩放、亮度随高度提升 |
| 3D 折线 | `ui.Chart3DLine` | 每行一条线 | 每行在各自的行平面上连成空间折线 |

快捷构造（一行出图）：`ui.Bar3DChart(key, labels, series...)` / `ui.Surface3DChart(...)` /
`ui.Scatter3DChart(...)` / `ui.Line3DChart(...)`，等价于 `Chart3DView(key, NewChart3D(kind, ...))`。

## 3. 数据怎么给

**默认（一行一个系列）**：`Series[r].Values[col]` 就是第 r 行第 col 列的值，`Series.Name` 是行名（图例），
`Labels[col]` 是列名（X 轴）。列数按最长的 `Values` / `Labels` 自动推断。

**矩阵模式**：显式给 `Rows` / `Cols`，`Series[0].Values` 按**行优先**铺满矩阵（曲面最常用）：

```go
c := ui.NewChart3D(ui.Chart3DSurface, nil, ui.Series{Name: "热度", Values: flat, Color: "#00cfe8"})
c.Rows, c.Cols = 9, 12 // flat 长度 9*12，按行优先取值
```

取值规则：`extent()` 自动求值域（全正值从 0 起算，负数保留），零高度的柱子不画；
值域退化（全为 0）时兜底成 0~1，不会出现除零。

## 4. 视角与交互

| 字段 / 方法 | 作用 |
| --- | --- |
| `Yaw` / `Pitch` | 初始视角（度）：Yaw 绕竖直轴，Pitch 俯仰（±85 限位）。0 值用默认 −38 / 26 |
| `Zoom` | 缩放倍率（>1 拉近），0 用 1 |
| `BarGap` | 柱间隙比例 0~0.6（默认 0.18，仅柱状图） |
| `Interactive` | 打开拖动旋转（`OnDrag`）/ 滚轮缩放（`OnScroll`）/ 点击拾取 |
| `SetView(yaw, pitch, zoom)` | 复位或跳转视角 |
| `View()` | 读当前运行态视角 |
| `OnPick(row, col)` | 点击数据元素回调：命中 26 逻辑像素内最近的锚点 |

运行态视角存在 `Chart3D` 内部，不会写回 `Yaw/Pitch/Zoom`，所以「复位」只需再调一次 `SetView`。

## 5. 外观

```go
c.ShowGrid = true    // 底面网格（默认 true）
c.ShowAxis = true    // 左侧值轴刻度 + 三条轴线（默认 true）
c.ShowLegend = true  // 顶部图例（默认 true）
c.Unit = "万"        // 值轴刻度后缀
c.BG = "#111827"     // 画布底色（留空透明，跟随节点背景）
c.Palette = []string{"#8b5cf6", "#06b6d4"} // 系列没给 Color 时的兜底配色
```

标题 / 列名 / 值刻度 / 图例都是**原生文本**（`TextRun` 画在纹理之上），跟随主题字体与 DPI，不进纹理。

## 6. 性能与缓存

- 与 `Chart` 一致：按「数据 + 视角 + 尺寸」指纹缓存一张 RGBA 纹理，不变时每帧只有 1 个 draw call；
- 光栅在 2× 超采样画布上做（`chartSS`），边缘不毛刺；
- 纹理边长上限 1600（3D 一圈有几十上百个面，比 2D 图表多几条数量级的填充，上限压得更低）；
- 数据量建议：柱状 ≤ 20×20，曲面 ≤ 60×60，再往上考虑抽稀或换 `game` 引擎。

## 7. 常见坑

| 现象 | 原因 |
| --- | --- |
| 图不变 | 直接改了 `Series` 里的切片但没 `ui.RequestRedraw()`；或每帧 `NewChart3D` 导致缓存对象一直换 |
| 拖动没反应 | 忘了 `Interactive = true` |
| 曲面是空的 | 行或列不足 2（会自动降级成散点）；或 `Rows/Cols` 与 `Values` 长度不匹配 |
| 点不到数据 | 没光栅过就跑点击（锚点在绘制时生成），以及没设 `OnPick` |
