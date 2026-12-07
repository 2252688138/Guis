// mario3d：用 guis 的 game 包（纯 Go 软件光栅化 3D 引擎）实现的 3D 超级玛丽。
//
// 玩法：横版侧视卷轴（相机固定 Z 轴、随 X 滚动），角色 / 敌人 / 场景全部是真 3D 几何体。
// 操作：← → / A D 左右移动，Shift 加速跑，Space / ↑ / W 跳跃（长按跳更高），P 暂停，R 重开。
//
// 调试：mario3d -shot [帧数] 离屏渲染一帧到 .zym/shots/shot.png 并打印渲染统计。
package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/2252688138/Guis/game"
	"github.com/2252688138/Guis/ui"
)

// debugNoBG 调试开关：置位时跳过背景装饰（MARIO_NOBG=1）。
var debugNoBG bool

func main() {
	debugNoBG = os.Getenv("MARIO_NOBG") != ""
	if len(os.Args) > 1 && os.Args[1] == "-shot" {
		runShot()
		return
	}

	// 桌面窗口程序不附控制台：编译时加 -H windowsgui 才是根治，这里兜底隐藏。
	hideConsoleWindow()

	eng := game.NewEngine(640, 360)
	gw := newGame(eng)
	eng.SetGame(gw)

	err := ui.Run(ui.Options{
		Title:  "3D 超级马里奥 · Guis",
		Width:  1280,
		Height: 720,
	}, func() *ui.Node {
		return ui.Column(
			ui.Viewport3D(&ui.Viewport3DOpts{
				Src:       eng,
				AutoFocus: true,
				OnKey:     eng.HandleKey,
				OnMouse:   eng.HandleMouse,
			}).Grow(1),
		)
	})
	if err != nil {
		log.Fatal(err)
	}
}

// teleportShot 调试：MARIO_START=x 把玩家直接放到指定横坐标。
func teleportShot(gw *gameWorld) {
	s := os.Getenv("MARIO_START")
	if s == "" || gw.player == nil {
		return
	}
	v, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return
	}
	gw.player.body.Pos.X = float32(v)
	gw.player.body.Pos.Y = 1.4
	gw.camX = clampf(float32(v)-1, camMinX, camMaxX)
	if os.Getenv("MARIO_BIG") != "" {
		gw.growPlayer()
	}
	if os.Getenv("MARIO_TEST_STOMP") != "" {
		// 把一个活着的敌人招到玩家正下方，并把玩家抛到它头顶上方（测踩踏/变壳）
		for _, e := range gw.enemies {
			if !e.alive {
				continue
			}
			if e.body.Pos.X < float32(v)-3 || e.body.Pos.X > float32(v)+8 {
				continue
			}
			e.body.Pos = game.V2(float32(v)+0.2, e.body.Pos.Y)
			e.facing = 0
			gw.player.body.Pos.X = e.body.Pos.X
			gw.player.body.Pos.Y = e.body.Pos.Y + 2.0
			gw.player.body.Vel.Y = -7
			fmt.Printf("TEST stomp: kind=%d enemyX=%.2f playerY=%.2f\n", e.kind, e.body.Pos.X, gw.player.body.Pos.Y)
			break
		}
	}
}

// runShot 离屏渲染（不需要开窗口，方便调试画面）。
func runShot() {
	debugNoBG = os.Getenv("MARIO_NOBG") != ""
	frames := 12
	if len(os.Args) > 2 {
		if v, err := strconv.Atoi(os.Args[2]); err == nil {
			frames = v
		}
	}
	eng := game.NewEngine(640, 360)
	gw := newGame(eng)
	eng.SetGame(gw)
	if os.Getenv("MARIO_DEMO") != "" {
		// 自动演示：一直向右跑 + 周期性跳跃，方便验证物理与交互
		for i := 0; i < frames; i++ {
			if i == 1 {
				teleportShot(gw)
			}
			eng.Input.HandleKey("d", true)
			if i%36 == 4 {
				eng.Input.HandleKey("space", true)
			}
			if i%36 == 22 {
				eng.Input.HandleKey("space", false)
			}
			eng.Tick(1.0 / 60.0)
		}
	} else {
		for i := 0; i < frames; i++ {
			if i == 1 {
				teleportShot(gw)
			}
			eng.Tick(1.0 / 60.0)
		}
	}
	img := eng.Render()
	if img == nil {
		fmt.Println("render nil")
		return
	}
	st := eng.Renderer.Stats()
	fmt.Printf("tri=%d culled=%d pixels=%d objects=%d sprites=%d ms=%.2f cam=(%.1f,%.1f) player=(%.2f,%.2f) score=%d coins=%d lives=%d state=%d big=%v\n",
		st.Triangles, st.Culled, st.Pixels, st.Objects, st.Sprites, st.Ms, gw.camX, gw.camY,
		gw.player.body.Pos.X, gw.player.body.Pos.Y, gw.score, gw.coinCount, gw.lives, gw.state, gw.player.big)
	for i, e := range gw.enemies {
		if i > 8 {
			break
		}
		fmt.Printf("  enemy[%d] kind=%d alive=%v shell=%v kick=%.2f squash=%.2f x=%.2f y=%.2f visible=%v\n",
			i, e.kind, e.alive, e.shell, e.kick, e.squash, e.body.Pos.X, e.body.Pos.Y, e.node.Visible)
	}
	if os.Getenv("MARIO_DUMP") != "" {
		eng.Scene.Each(func(n *game.Node) {
			if n.Mesh == nil {
				return
			}
			b := n.Mesh.Bounds
			fmt.Printf("  %-10s pos=(%.1f,%.1f,%.1f) scl=(%.2f,%.2f,%.2f) size=(%.2f,%.2f,%.2f) tri=%d vis=%v\n",
				n.Name, n.Pos.X, n.Pos.Y, n.Pos.Z, n.Scl.X, n.Scl.Y, n.Scl.Z,
				(b.Max.X-b.Min.X)*n.Scl.X, (b.Max.Y-b.Min.Y)*n.Scl.Y, (b.Max.Z-b.Min.Z)*n.Scl.Z,
				n.Mesh.TriCount(), n.Visible)
		})
	}
	_ = os.MkdirAll(".zym/shots", 0o755)
	f, err := os.Create(".zym/shots/shot.png")
	if err != nil {
		fmt.Println("create:", err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fmt.Println("encode:", err)
	}
	fmt.Println("saved .zym/shots/shot.png", img.Rect.Dx(), "x", img.Rect.Dy())
}
