package main

import (
	"math"

	"github.com/2252688138/Guis/game"
)

const (
	// cellGap 方块立方体边长（<1 留出缝隙，看出网格感）。
	blockSize = 0.92
	// wellDepth 井的厚度（Z 方向）。
	wellDepth = 2.2
)

// worldX 棋盘列 → 世界 X（棋盘居中）。
func worldX(c int) float32 { return float32(c) - float32(boardW-1)/2 }

// worldY 棋盘行 → 世界 Y（行 0 在顶部）。
func worldY(r int) float32 { return float32(boardH-1)/2 - float32(r) }

// buildScene 一次性搭建井体、网格线与方块节点池。
func (g *gameWorld) buildScene() {
	sc := g.eng.Scene
	bg := game.RGB(8, 12, 20)
	sc.Background = bg
	g.eng.Renderer.BgColor = bg
	sc.SetAmbientIntensity(0.45)
	sc.AddSun(game.V3(-0.45, -1, -0.55), 1.05)
	sc.AddPointLight(game.V3(0, 8, 14), 70, 0.5)

	wallMat := game.DefaultMaterial().WithColor(game.RGB(22, 30, 46))
	floorMat := game.DefaultMaterial().WithColor(game.RGB(16, 22, 34))
	gridMat := game.DefaultMaterial().WithColor(game.RGB(40, 58, 88))
	gridMat.Specular = 0

	w, h := float32(boardW), float32(boardH)

	// 后墙。
	back := game.NewMeshNode("back", game.NewBox(w+1.2, h+1.2, 0.4), wallMat)
	back.Pos = game.V3(0, 0, -wellDepth/2-0.2)
	sc.Add(back)

	// 左 / 右墙。
	left := game.NewMeshNode("left", game.NewBox(0.4, h+1.2, wellDepth), wallMat)
	left.Pos = game.V3(-w/2-0.2, 0, 0)
	right := game.NewMeshNode("right", game.NewBox(0.4, h+1.2, wellDepth), wallMat)
	right.Pos = game.V3(w/2+0.2, 0, 0)
	sc.Add(left, right)

	// 底板。
	floor := game.NewMeshNode("floor", game.NewBox(w+1.2, 0.4, wellDepth), floorMat)
	floor.Pos = game.V3(0, -h/2-0.2, 0)
	sc.Add(floor)

	// 后墙上的网格线：横向 h+1 条、纵向 w+1 条。
	for r := 0; r <= boardH; r++ {
		line := game.NewMeshNode("gh", game.NewBox(w, 0.05, 0.05), gridMat)
		line.Pos = game.V3(0, worldY(r)+0.5, -wellDepth/2+0.05)
		sc.Add(line)
	}
	for c := 0; c <= boardW; c++ {
		line := game.NewMeshNode("gv", game.NewBox(0.05, h, 0.05), gridMat)
		line.Pos = game.V3(worldX(c)-0.5, 0, -wellDepth/2+0.05)
		sc.Add(line)
	}

	// 落点幽灵材质。
	g.ghostMat = game.DefaultMaterial().WithColor(game.RGB(150, 200, 255))
	g.ghostMat.Alpha = 0.18
	g.ghostMat.Specular = 0

	// 已落方块节点池：位置固定，靠 Visible / Material 切换。
	for r := 0; r < boardH; r++ {
		for c := 0; c < boardW; c++ {
			n := game.NewMeshNode("block", g.box, g.mats[1])
			n.Pos = game.V3(worldX(c), worldY(r), 0)
			n.Visible = false
			g.blocks[r][c] = n
			sc.Add(n)
		}
	}

	// 活动方块与幽灵方块各 4 个节点。
	for i := 0; i < 4; i++ {
		n := game.NewMeshNode("piece", g.box, g.mats[1])
		n.Visible = false
		g.pieceNodes[i] = n
		sc.Add(n)

		gh := game.NewMeshNode("ghost", g.box, g.ghostMat)
		gh.Visible = false
		g.ghostNodes[i] = gh
		sc.Add(gh)
	}

	g.updateCamera(0)
}

// autoDist 按视口宽高比算出让整个井刚好入画的距离。
func (g *gameWorld) autoDist() float32 {
	w, h := g.eng.ClientSize()
	if w <= 0 || h <= 0 {
		return 30
	}
	aspect := float32(w) / float32(h)
	t := float32(math.Tan(46 * math.Pi / 360))
	dH := (boardH + 2.4) / 2 / t
	dW := (boardW + 3.0) / 2 / (t * aspect)
	if dW > dH {
		dH = dW
	}
	return dH * 1.02
}

// updateCamera 按 yaw / pitch / zoom 摆放透视相机，并叠加消行震动。
func (g *gameWorld) updateCamera(dt float32) {
	cam := g.eng.Camera
	if cam == nil {
		cam = game.NewCamera()
		g.eng.Camera = cam
		g.eng.Scene.Camera = cam
	}
	if g.pitch < -0.35 {
		g.pitch = -0.35
	}
	if g.pitch > 0.95 {
		g.pitch = 0.95
	}
	dist := clampf(g.autoDist()*g.zoom, 12, 120)

	cy := dist * sinf(g.pitch)
	cr := dist * cosf(g.pitch)
	cx := cr * sinf(g.yaw)
	cz := cr * cosf(g.yaw)

	shakeX, shakeY := float32(0), float32(0)
	if g.shake > 0 {
		shakeX = (g.rnd.Float32()*2 - 1) * g.shake * 0.35
		shakeY = (g.rnd.Float32()*2 - 1) * g.shake * 0.35
	}
	cam.Pos = game.V3(cx+shakeX, cy+shakeY+1.5, cz)
	cam.Target = game.V3(shakeX*0.4, -0.5, 0)
	cam.Up = game.V3(0, 1, 0)
	cam.FOVY = 46 // Camera.Proj 内部会对 FOVY 再做 Radians，这里必须传角度
	cam.Near, cam.Far = 1, 260
	// 渲染读的是 Scene.Camera，这里显式同步，避免两处相机不同步。
	g.eng.Scene.Camera = cam
}

// syncScene 把棋盘 / 活动方块状态刷到场景节点上（每帧调用）。
func (g *gameWorld) syncScene() {
	showPiece := g.st == stateRunning || g.st == statePaused || g.st == stateOver

	for r := 0; r < boardH; r++ {
		for c := 0; c < boardW; c++ {
			n := g.blocks[r][c]
			v := g.board[r][c]
			if v == 0 {
				n.Visible = false
				continue
			}
			n.Visible = true
			if g.clearing && g.clearMark[r] {
				n.Material = g.flashMat
			} else {
				n.Material = g.mats[v]
			}
		}
	}

	for i, n := range g.pieceNodes {
		if !showPiece || g.cur.kind < 0 || i >= 4 {
			n.Visible = false
			continue
		}
		cell := shapes[g.cur.kind].rots[g.cur.rot][i]
		row, col := g.cur.row+cell.R, g.cur.col+cell.C
		if row < 0 {
			n.Visible = false
			continue
		}
		n.Visible = true
		n.Pos = game.V3(worldX(col), worldY(row), 0)
		n.Material = g.mats[g.cur.kind+1]
	}

	// 落点幽灵。
	ghostRow, ok := 0, false
	if showPiece && g.st == stateRunning && g.cur.kind >= 0 {
		p := g.cur
		for {
			p.row++
			if g.collide(p) {
				p.row--
				break
			}
		}
		ghostRow, ok = p.row-g.cur.row, p.row != g.cur.row
	}
	for i, n := range g.ghostNodes {
		if !ok || i >= 4 {
			n.Visible = false
			continue
		}
		cell := shapes[g.cur.kind].rots[g.cur.rot][i]
		row, col := ghostRow+g.cur.row+cell.R, g.cur.col+cell.C
		n.Visible = row >= 0
		n.Pos = game.V3(worldX(col), worldY(row), 0)
	}
}
