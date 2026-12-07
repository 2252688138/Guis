package main

import (
	"math"
	"math/rand"
	"time"

	"github.com/2252688138/Guis/game"
	"github.com/2252688138/Guis/ui"
)

const (
	boardW = 10
	boardH = 20

	pi = float32(math.Pi)
)

func sinf(x float32) float32 { return float32(math.Sin(float64(x))) }
func cosf(x float32) float32 { return float32(math.Cos(float64(x))) }

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clampf(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// rgbOf 0xRRGGBB → game.RGBA。
func rgbOf(hex uint32) game.RGBA {
	return game.RGB(uint8(hex>>16), uint8(hex>>8), uint8(hex))
}

type gameState uint8

const (
	stateRunning gameState = iota
	statePaused
	stateOver
)

// piece 活动方块：kind 0..6、rot 0..3、col/row 为 4×4 包围盒左上角在棋盘中的位置。
type piece struct {
	kind, rot int
	col, row  int
}

// gameWorld 同时实现 game.Game（3D 逻辑）与 UI 侧栏的数据源。
type gameWorld struct {
	eng *game.Engine

	box      *game.Mesh
	mats     [8]*game.Material
	ghostMat *game.Material
	flashMat *game.Material

	board      [boardH][boardW]uint8
	blocks     [boardH][boardW]*game.Node
	pieceNodes [4]*game.Node
	ghostNodes [4]*game.Node
	clearMark  [boardH]bool

	cur  piece
	next int
	bag  []int

	st      gameState
	dropAcc float32
	score   int
	lines   int
	level   int

	clearRows []int
	clearT    float32
	clearing  bool

	moveDir int
	moveT   float32

	yaw, pitch, zoom float32
	drag             bool
	lastX, lastY     float32
	shake            float32

	rnd     *rand.Rand
	started bool
}

func newGameWorld(eng *game.Engine) *gameWorld {
	g := &gameWorld{
		eng:   eng,
		box:   game.NewBox(blockSize, blockSize, blockSize),
		yaw:   0.32,
		pitch: 0.22,
		zoom:  1,
		level: 1,
		rnd:   rand.New(rand.NewSource(time.Now().UnixNano())),
		cur:   piece{kind: -1},
		next:  1,
		st:    stateRunning,
	}
	for i := 1; i < 8; i++ {
		c := rgbOf(shapes[i-1].color)
		m := game.DefaultMaterial().WithColor(c)
		m.Specular = 0.45
		m.Shininess = 42
		m.Emissive = c.Scale(0.3)
		g.mats[i] = m
	}
	g.mats[0] = g.mats[1]
	g.flashMat = game.DefaultMaterial().WithColor(game.RGB(255, 255, 255))
	g.flashMat.Specular = 0.9
	g.flashMat.Shininess = 80
	return g
}

// —— game.Game 接口 ——

func (g *gameWorld) Init(w *game.World) {
	if g.started {
		return
	}
	g.started = true
	g.buildScene()
	g.reset()
}

func (g *gameWorld) Update(dt float32) {
	if !g.started {
		return
	}
	g.updateCamera(dt)
	g.syncScene()
}

func (g *gameWorld) FixedUpdate(dt float32) {
	if !g.started || dt <= 0 {
		return
	}
	if g.shake > 0 {
		g.shake = clampf(g.shake-dt*3, 0, 1)
	}
	if g.clearing {
		g.clearT -= dt
		if g.clearT <= 0 {
			g.finishClear()
		}
		return
	}
	if g.st != stateRunning {
		return
	}
	g.handleInput(dt)
	if g.st != stateRunning || g.clearing {
		return
	}

	interval := g.dropInterval()
	soft := g.softDropping()
	g.dropAcc += dt
	if soft {
		g.dropAcc += dt * 7
	}
	for g.dropAcc >= interval {
		g.dropAcc -= interval
		if !g.move(0, 1) {
			g.lock()
			break
		}
		if soft {
			g.score++
		}
	}
}

func (g *gameWorld) Draw(sc *game.Scene) {}

// —— 游戏流程 ——

func (g *gameWorld) reset() {
	g.board = [boardH][boardW]uint8{}
	for i := range g.clearMark {
		g.clearMark[i] = false
	}
	g.clearRows = g.clearRows[:0]
	g.clearing = false
	g.bag = g.bag[:0]
	g.score, g.lines, g.level = 0, 0, 1
	g.dropAcc, g.moveDir, g.moveT, g.shake = 0, 0, 0, 0
	g.next = g.nextKind()
	g.st = stateRunning
	g.spawn()
}

func (g *gameWorld) nextKind() int {
	if len(g.bag) == 0 {
		bag := []int{0, 1, 2, 3, 4, 5, 6}
		g.rnd.Shuffle(len(bag), func(i, j int) { bag[i], bag[j] = bag[j], bag[i] })
		g.bag = bag
	}
	k := g.bag[0]
	g.bag = g.bag[1:]
	return k
}

func (g *gameWorld) spawn() {
	g.cur = piece{kind: g.next, rot: 0, col: 3, row: -1}
	g.next = g.nextKind()
	g.dropAcc = 0
	if g.collide(g.cur) {
		g.cur.row = 0
		if g.collide(g.cur) {
			g.st = stateOver
		}
	}
}

func (g *gameWorld) collide(p piece) bool {
	for _, q := range shapes[p.kind].rots[p.rot&3] {
		r, c := p.row+q.R, p.col+q.C
		if c < 0 || c >= boardW || r >= boardH {
			return true
		}
		if r >= 0 && g.board[r][c] != 0 {
			return true
		}
	}
	return false
}

func (g *gameWorld) move(dc, dr int) bool {
	p := g.cur
	p.col += dc
	p.row += dr
	if g.collide(p) {
		return false
	}
	g.cur = p
	return true
}

func (g *gameWorld) rotate(dir int) {
	if g.cur.kind < 0 {
		return
	}
	p := g.cur
	p.rot = (p.rot + dir + 4) & 3
	kicks := [][2]int{{0, 0}, {-1, 0}, {1, 0}, {-2, 0}, {2, 0}, {0, -1}, {-1, -1}, {1, -1}}
	for _, k := range kicks {
		q := p
		q.col += k[0]
		q.row += k[1]
		if !g.collide(q) {
			g.cur = q
			return
		}
	}
}

func (g *gameWorld) hardDrop() {
	if g.cur.kind < 0 {
		return
	}
	n := 0
	for {
		next := g.cur
		next.row++
		if g.collide(next) {
			break
		}
		g.cur = next
		n++
	}
	g.score += n * 2
	g.lock()
}

func (g *gameWorld) lock() {
	if g.cur.kind < 0 {
		return
	}
	top := false
	for _, q := range shapes[g.cur.kind].rots[g.cur.rot] {
		r, c := g.cur.row+q.R, g.cur.col+q.C
		if r < 0 {
			top = true
			continue
		}
		g.board[r][c] = uint8(g.cur.kind + 1)
	}
	g.cur = piece{kind: -1}
	if top {
		g.st = stateOver
		ui.RequestRedraw()
		return
	}

	g.clearRows = g.clearRows[:0]
	for r := 0; r < boardH; r++ {
		full := true
		for c := 0; c < boardW; c++ {
			if g.board[r][c] == 0 {
				full = false
				break
			}
		}
		if full {
			g.clearRows = append(g.clearRows, r)
		}
	}
	if len(g.clearRows) == 0 {
		g.spawn()
		return
	}
	g.clearing = true
	g.clearT = 0.18
	g.shake = 0.9
	for _, r := range g.clearRows {
		g.clearMark[r] = true
	}
}

func (g *gameWorld) isClearRow(r int) bool {
	for _, x := range g.clearRows {
		if x == r {
			return true
		}
	}
	return false
}

func (g *gameWorld) finishClear() {
	var nb [boardH][boardW]uint8
	w := boardH - 1
	for r := boardH - 1; r >= 0; r-- {
		if g.isClearRow(r) {
			continue
		}
		nb[w] = g.board[r]
		w--
	}
	g.board = nb
	for i := range g.clearMark {
		g.clearMark[i] = false
	}

	n := len(g.clearRows)
	table := [5]int{0, 100, 300, 500, 800}
	g.score += table[minInt(n, 4)] * g.level
	g.lines += n
	g.level = 1 + g.lines/10
	g.clearRows = g.clearRows[:0]
	g.clearing = false
	g.spawn()
}

func (g *gameWorld) dropInterval() float32 {
	return clampf(0.85-float32(g.level-1)*0.07, 0.08, 0.85)
}

func (g *gameWorld) softDropping() bool {
	in := g.eng.Input
	if in == nil {
		return false
	}
	return in.KeyDown("arrowdown") || in.KeyDown("s")
}

func (g *gameWorld) handleInput(dt float32) {
	in := g.eng.Input
	if in == nil {
		return
	}
	if in.KeyPressed("p") || in.KeyPressed("escape") {
		g.togglePause()
		return
	}
	if in.KeyPressed("r") {
		g.reset()
		ui.RequestRedraw()
		return
	}
	if in.KeyPressed("arrowup") || in.KeyPressed("w") || in.KeyPressed("x") {
		g.rotate(1)
	}
	if in.KeyPressed("z") || in.KeyPressed("ctrl") {
		g.rotate(-1)
	}
	if in.KeyPressed("space") {
		g.hardDrop()
		return
	}
	if in.KeyDown("q") {
		g.yaw += dt * 1.6
	}
	if in.KeyDown("e") {
		g.yaw -= dt * 1.6
	}

	held := 0
	if in.KeyDown("arrowleft") || in.KeyDown("a") {
		held = -1
	} else if in.KeyDown("arrowright") || in.KeyDown("d") {
		held = 1
	}
	if held != g.moveDir {
		g.moveDir, g.moveT = held, 0.17
		if held != 0 {
			g.move(held, 0)
		}
	} else if held != 0 {
		g.moveT -= dt
		if g.moveT <= 0 {
			g.move(held, 0)
			g.moveT = 0.05
		}
	}
}

// —— 交互（面板按钮 / 鼠标视角）——

func (g *gameWorld) togglePause() {
	switch g.st {
	case stateRunning:
		g.st = statePaused
	case statePaused:
		g.st = stateRunning
	case stateOver:
		g.reset()
	}
	ui.RequestRedraw()
}

func (g *gameWorld) restart() {
	g.reset()
	ui.RequestRedraw()
}

func (g *gameWorld) handleMouse(x, y float32, button int, down bool) {
	if button < 0 {
		if g.drag {
			g.yaw -= (x - g.lastX) * 0.01
			g.pitch = clampf(g.pitch+(y-g.lastY)*0.006, -0.35, 0.95)
			g.lastX, g.lastY = x, y
			ui.RequestRedraw()
		}
		g.eng.HandleMouse(x, y, button, down)
		return
	}
	if button == 0 {
		g.drag = down
		g.lastX, g.lastY = x, y
	}
	g.eng.HandleMouse(x, y, button, down)
}

func (g *gameWorld) handleWheel(dy float32) {
	g.zoom = clampf(g.zoom+dy*0.05, 0.55, 2.2)
	ui.RequestRedraw()
	g.eng.HandleWheel(dy)
}

// debugFill 截图调试用：在底部铺几行方块，让画面有内容。
func (g *gameWorld) debugFill() {
	for row := boardH - 1; row >= boardH-9; row-- {
		for c := 0; c < boardW; c++ {
			if g.rnd.Intn(10) < 7 {
				g.board[row][c] = uint8(g.rnd.Intn(7) + 1)
			}
		}
	}
	g.cur = piece{kind: 2, rot: 0, col: 3, row: 4}
}
