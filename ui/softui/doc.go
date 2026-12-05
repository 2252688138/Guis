// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

// Package softui 提供一套纯 CPU 绘制的 UI 组件：按钮 / 图标按钮 / 开关 / 复选 /
// 单选 / 滑块 / 分段 / 进度 / 加载 / 徽章 / 标签 / 头像 / 卡片 / 滚动条 / 轻提示 /
// 输入框 / 表格 / 页签 / 列表 / 侧栏导航 / 统计卡 / 键值表 / 折线 / 柱状 / 环形 / 迷你走势。
//
// 与 GPU 路线的分工：
//
//   - ui 包的控件是节点树 + 顶点合成（WGL / WebGL / GLES），适合常规桌面窗口；
//   - softui 的控件全部在一决 ui.Surface 上逐像素光栅，框架只把脏矩形当纹理贴上去，
//     零顶点、零着色器。适合无 GPU / 弱 GPU 环境、内嵌小窗、安卓低端机与 wasm，
//     也适合「整窗只有一张画布」的仪表盘式界面。
//
// 立即模式用法（所有状态都在 *Ctx 里，界面每帧重画一次）：
//
//	surf := ui.NewSurface("dash", ui.SurfaceOptions{W: 1024, H: 640, Scale: ui.UIScale()})
//	c := softui.New(surf, softui.Dark())   // 构造一次，长期持有
//
//	node := ui.SurfaceNode(surf, *ui.St().W(1024).H(640))
//	node.OnHoverAt = func(x, y float32) { c.OnPointerMove(x, y, true) }
//	node.OnClickAt = func(x, y float32) { c.OnPointerDown(x, y); c.OnPointerUp(x, y) }
//	node.OnDrag = func(x, y float32) { c.OnPointerMove(x, y, true) }
//
//	// 每帧：
//	surf.BeginFrame()
//	c.BeginFrame(dt)
//	if c.Button("save", ui.Rect(24, 24, 96, 32), "保存", softui.Primary) { … }
//	c.EndFrame()
//	surf.EndFrame()
//
// 命中采用「上一帧登记、本帧结算」：按下时的命中区来自上一帧的绘制结果，倒查最后
// 一个命中项即为最上层控件（绘制顺序即 z 序）。因此点击反馈会晚一帧生效，这与
// Dear ImGui / 立即模式 GUI 的通行做法一致。
//
// 键盘与文本输入：
//
//	c.OnKey(softui.KeyEvent{Rune: 'a'})        // 可打印字符
//	c.OnKey(softui.KeyEvent{Key: "backspace"}) // 退格；还支持 delete/left/right/home/end/enter/esc
//	c.OnInput("粘贴的文字")                     // 粘贴 / 输入法上屏
//
// 主体色由 Palette 决定（Dark / Light 两套内置，也可自定义后 SetPalette 切换）。
// 需要动画（加载圈、流动斜纹、光标闪烁）时每帧调用 BeginFrame 并请求重绘即可。
package softui
