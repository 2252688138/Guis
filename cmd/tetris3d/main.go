// tetris3d：用 guis 的 game 包（纯 Go 软件光栅化 3D 引擎）实现的 3D 俄罗斯方块。
//
// 玩法：经典 10×20 落块规则，井体 / 方块 / 网格线全部是 3D 立方体几何；
// 鼠标左键拖动环绕观察、滚轮缩放，Q / E 也能转视角。
// 操作：← → 移动，↑ / X 顺时针旋转，Z 逆时针旋转，↓ 软降，空格硬降，P 暂停，R 重开。
//
// 调试：tetris3d -shot [帧数] 离屏渲染一帧到 .zym/shots/tetris3d.png。
package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/2252688138/Guis/game"
	"github.com/2252688138/Guis/internal/geom"
	"github.com/2252688138/Guis/internal/gpu"
	"github.com/2252688138/Guis/ui"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-shot" {
		runShot()
		return
	}
	hideConsoleWindow()

	eng := game.NewEngine(720, 400)
	gw := newGameWorld(eng)
	eng.SetGame(gw)

	err := ui.Run(ui.Options{
		Title:     "3D 俄罗斯方块 · Guis",
		Width:     1120,
		Height:    820,
		Resizable: true,
	}, func() *ui.Node {
		return ui.Column(
			ui.Row(
				ui.Viewport3D(&ui.Viewport3DOpts{
					Src:       eng,
					AutoFocus: true,
					OnKey:     eng.HandleKey,
					OnMouse:   gw.handleMouse,
					OnWheel:   gw.handleWheel,
				}).Grow(1),
				gw.panel(),
			).Grow(1),
		)
	})
	if err != nil {
		log.Fatal(err)
	}
}

// panel 右侧信息面板（每帧由 view() 重建，天然跟随游戏状态刷新）。
func (g *gameWorld) panel() *ui.Node {
	txt := func(s string, size float32, hex uint32, weight int32) *ui.Node {
		return ui.Text(s).St(&ui.Style{FontSize: size, Color: gpu.Hex(hex), FontWeight: weight})
	}
	stat := func(k string, v int) *ui.Node {
		return ui.Row(
			txt(k, 13, 0x8FA3BF, 0),
			ui.Spacer().Grow(1),
			txt(strconv.Itoa(v), 16, 0xE8F1FF, 700),
		).St(&ui.Style{Gap: 8})
	}
	hr := func() *ui.Node {
		return ui.Box().St(&ui.Style{Height: 1, WidthPct: 100, Bg: gpu.Hex(0x223250)})
	}

	stateText, pauseLabel := "进行中", "暂停游戏"
	switch g.st {
	case statePaused:
		stateText, pauseLabel = "已暂停", "继续游戏"
	case stateOver:
		stateText, pauseLabel = "游戏结束", "重新开始"
	}

	return ui.Column(
		ui.Row(
			txt("3D 俄罗斯方块", 20, 0xF2F7FF, 700),
			ui.Spacer().Grow(1),
			txt(stateText, 12, 0x7FB4FF, 0),
		).St(&ui.Style{Gap: 8}),
		txt("纯 Go 软件光栅化 · guis game 包", 11, 0x607089, 0),
		hr(),
		stat("分数", g.score),
		stat("消行", g.lines),
		stat("等级", g.level),
		hr(),
		txt("下一个", 13, 0x8FA3BF, 0),
		g.preview(),
		hr(),
		txt("操作说明", 13, 0x8FA3BF, 0),
		txt("← →   左右移动", 12, 0xA9BDD8, 0),
		txt("↑ / X  顺时针旋转    Z  逆时针", 12, 0xA9BDD8, 0),
		txt("↓  软降          空格  硬降", 12, 0xA9BDD8, 0),
		txt("P 暂停 / 继续        R 重开", 12, 0xA9BDD8, 0),
		txt("鼠标拖动转视角，滚轮缩放", 12, 0x7C8CA6, 0),
		hr(),
		ui.Button(pauseLabel, g.togglePause).St(&ui.Style{WidthPct: 100, Height: 36}),
		ui.Button("重新开始", g.restart).St(&ui.Style{WidthPct: 100, Height: 36}),
	).St(&ui.Style{
		Width:       268,
		Pad:         geom.All(18),
		Gap:         12,
		Bg:          gpu.Hex(0x0E1422),
		Border:      1,
		BorderColor: gpu.Hex(0x22304A),
	})
}

// preview 下一个方块的迷你网格预览。
func (g *gameWorld) preview() *ui.Node {
	k := g.next
	if k < 0 || k > 6 {
		k = 0
	}
	ps := shapes[k].rots[0]
	minC, maxC, minR, maxR := bounds(ps)
	on := func(r, c int) bool {
		for _, p := range ps {
			if p.R == r && p.C == c {
				return true
			}
		}
		return false
	}
	blockCol, emptyCol := gpu.Hex(shapes[k].color), gpu.Hex(0x182238)
	rows := make([]*ui.Node, 0, maxR-minR+1)
	for r := minR; r <= maxR; r++ {
		cells := make([]*ui.Node, 0, maxC-minC+1)
		for c := minC; c <= maxC; c++ {
			col := emptyCol
			if on(r, c) {
				col = blockCol
			}
			cells = append(cells, ui.Box().St(&ui.Style{
				Width: 20, Height: 20, Radius: [4]float32{4, 4, 4, 4}, Bg: col,
			}))
		}
		rows = append(rows, ui.Row(cells...).St(&ui.Style{Gap: 4}))
	}
	return ui.Column(rows...).St(&ui.Style{Gap: 4})
}

// runShot 离屏渲染一帧，用于冒烟测试与 README 截图。
func runShot() {
	frames := 120
	if len(os.Args) > 2 {
		if v, err := strconv.Atoi(os.Args[2]); err == nil {
			frames = v
		}
	}
	eng := game.NewEngine(960, 540)
	gw := newGameWorld(eng)
	eng.SetGame(gw)
	if v := os.Getenv("TETRIS_ZOOM"); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil {
			gw.zoom = float32(f)
		}
	}
	if v := os.Getenv("TETRIS_YAW"); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil {
			gw.yaw = float32(f)
		}
	}
	if v := os.Getenv("TETRIS_PITCH"); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil {
			gw.pitch = float32(f)
		}
	}
	outPath := ".zym/shots/tetris3d.png"
	if v := os.Getenv("TETRIS_SHOT"); v != "" {
		outPath = v
	}
	for i := 0; i < frames; i++ {
		eng.Tick(1.0 / 60.0)
	}
	gw.debugFill()
	eng.Tick(1.0 / 60.0)

	img := eng.Render()
	st := eng.Renderer.Stats()
	fmt.Printf("shot: %s %v tris=%d objects=%d ms=%.1f score=%d lines=%d\n",
		outPath, img.Bounds(), st.Triangles, st.Objects, st.Ms, gw.score, gw.lines)
	if err := os.MkdirAll(".zym/shots", 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(outPath)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
