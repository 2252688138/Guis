package main

import (
	"math"

	"github.com/2252688138/Guis/game"
)

// —— 世界尺度：1 单位 = 1 米；地面顶部 y = 0；相机在 +Z 侧看向 -Z ——
const (
	camZ       = 8.6
	camBaseY   = 2.72
	camMinX    = 8.0
	camMaxX    = 183.0
	flagX      = 182.0
	levelRight = 196.0
)

// blockKind 方块种类。
type blockKind int

const (
	bkBrick blockKind = iota
	bkQuestion
	bkStone
)

// 问号块内容。
const (
	itemCoin = 1
	itemMush = 2
)

// block 可交互方块（砖块 / 问号块 / 硬石块）。
type block struct {
	node  *game.Node
	box   game.AABB2
	kind  blockKind
	item  int
	alive bool
	used  bool // 问号块是否已被顶过
	baseY float32
	bump  float32 // 顶起动画剩余时间
}

// coinEnt 关卡金币。
type coinEnt struct {
	node *game.Node
	x, y float32
	got  bool
}

type enemyKind int

const (
	enGoomba enemyKind = iota
	enKoopa
	enKoopaRed
)

// enemy 敌人。body 复用 PlatformerBody 的落地 / 撞墙解算。
type enemy struct {
	kind   enemyKind
	node   *game.Node
	body   *game.PlatformerBody
	alive  bool
	squash float32 // >0 被踩扁动画计时
	anim   float32
	facing float32
	shell  bool    // 乌龟壳状态
	kick   float32 // 龟壳被踢后的速度
}

// itemEnt 蘑菇道具。
type itemEnt struct {
	node    *game.Node
	body    *game.PlatformerBody
	state   int
	riseT   float32
	targetY float32
	dir     float32
	alive   bool
}

type groundSpan struct{ x0, x1 float32 }

// 地面段（中间留三个坑）。
var groundSpans = []groundSpan{
	{-14, 38}, {41, 78}, {81, 132}, {135, 196},
}

type blockDef struct {
	x, y float32
	kind blockKind
	item int
}

// 砖块 / 问号块 / 石头布局（x 为块中心，y 为块底边）。
var blockDefs = []blockDef{
	// —— 起始区 ——
	{10, 2.4, bkQuestion, itemCoin},
	{12, 2.4, bkBrick, 0},
	{13, 2.4, bkBrick, 0},
	{14, 2.4, bkQuestion, itemMush},
	{18, 2.4, bkBrick, 0},
	{19, 2.4, bkQuestion, itemCoin},
	{20, 2.4, bkBrick, 0},
	{26, 2.4, bkBrick, 0},
	{27, 2.4, bkQuestion, itemCoin},
	{28, 2.4, bkBrick, 0},
	{27, 6, bkQuestion, itemCoin},
	// —— 水管区 ——
	{44, 2.4, bkBrick, 0},
	{45, 2.4, bkQuestion, itemCoin},
	{46, 2.4, bkBrick, 0},
	{58, 2.4, bkBrick, 0},
	{59, 2.4, bkQuestion, itemMush},
	{60, 2.4, bkBrick, 0},
	{64, 2.4, bkBrick, 0},
	{65, 2.4, bkBrick, 0},
	{66, 2.4, bkBrick, 0},
	{70, 6, bkQuestion, itemCoin},
	{71, 6, bkBrick, 0},
	// —— 浮空平台区 ——
	{88, 6.4, bkQuestion, itemMush},
	{99, 2.4, bkBrick, 0},
	{100, 2.4, bkQuestion, itemCoin},
	{101, 2.4, bkBrick, 0},
	{104, 2.4, bkBrick, 0},
	{105, 2.4, bkBrick, 0},
	{106, 2.4, bkQuestion, itemCoin},
	{107, 2.4, bkBrick, 0},
	{112, 6, bkBrick, 0},
	{113, 6, bkQuestion, itemCoin},
	{114, 6, bkBrick, 0},
	// —— 终局区 ——
	{150, 2.4, bkBrick, 0},
	{151, 2.4, bkQuestion, itemMush},
	{152, 2.4, bkBrick, 0},
	{168, 2.4, bkBrick, 0},
	{169, 2.4, bkQuestion, itemCoin},
	{170, 2.4, bkBrick, 0},
	{169, 6, bkBrick, 0},
}

// 石阶金字塔（终局区）。
var stoneSteps = []blockDef{
	{150, 0, bkStone, 0},
}

type coinDef struct{ x, y float32 }

// 关卡金币位置（x, y 为中心高度）。
var coinDefs = []coinDef{
	{10.5, 4.6}, {12.5, 4.6}, {14.5, 4.6},
	{18.5, 4.6}, {19.5, 4.6},
	{24, 1.6}, {25, 1.6},
	{30, 1.6}, {31, 1.6}, {32, 1.6},
	{39.5, 2.4}, // 坑上方
	{48, 4.6}, {49, 4.6},
	{56, 1.6}, {57, 1.6},
	{62, 1.6}, {63, 1.6},
	{70.5, 4.6}, {71.5, 4.6},
	{75, 1.6}, {76, 1.6},
	{79.5, 2.4},
	{85, 4.4}, {87, 4.4}, {89, 4.4}, {91, 4.4},
	{88.5, 4.5},
	{95, 1.6}, {96, 1.6}, {97, 1.6},
	{100.5, 4.6}, {106.5, 4.6},
	{112.5, 4.2}, {113.5, 4.2},
	{120, 1.6}, {121.5, 1.6}, {123, 1.6},
	{126, 1.6}, {127.5, 1.6},
	{133.5, 2.4},
	{140, 1.6}, {141.5, 1.6}, {143, 1.6},
	{155, 1.8}, {156.5, 2.6}, {158, 3.4},
	{166, 1.6}, {167, 1.6},
	{175, 1.6}, {176.5, 1.6}, {178, 1.6},
}

type spawnDef struct {
	x     float32
	kind  enemyKind
	onTop bool // 站在平台上（按 y 指定）
	y     float32
}

var spawnDefs = []spawnDef{
	{24, enGoomba, true, 0},
	{33, enGoomba, true, 0},
	{50, enGoomba, true, 0},
	{56, enKoopa, true, 0},
	{62, enGoomba, true, 0},
	{68, enGoomba, true, 0},
	{70, enGoomba, true, 0},
	{86, enGoomba, false, 3.2},
	{90, enGoomba, false, 3.2},
	{97, enKoopa, true, 0},
	{103, enGoomba, true, 0},
	{109, enGoomba, true, 0},
	{116, enKoopaRed, true, 0},
	{120, enGoomba, true, 0},
	{126, enGoomba, true, 0},
	{140, enGoomba, true, 0},
	{143, enKoopa, true, 0},
	{160, enGoomba, true, 0},
	{163, enGoomba, true, 0},
}

type pipeDef struct {
	x      float32
	height float32
}

var pipeDefs = []pipeDef{
	{48, 1.8},
	{52, 2.2},
	{120.5, 1.8},
	{172, 2.1},
}

// 单向浮空平台（x0,x1,y）。
type platDef struct{ x0, x1, y float32 }

var platDefs = []platDef{
	{84, 93, 2.6},
	{110, 117, 2.8},
	{145, 149, 2.5},
}

// —— 构建 ——

func (g *gameWorld) buildLevel() {
	p := g.pal
	sc := g.eng.Scene

	// 地面
	for _, sp := range groundSpans {
		w := sp.x1 - sp.x0
		cx := (sp.x0 + sp.x1) / 2
		sc.Add(boxNode("dirt", w, 2.4, 3.2, p.dirt, cx, -1.2, 0))
		for x := sp.x0; x < sp.x1-0.01; x += 2 {
			tw := float32(2)
			if x+tw > sp.x1 {
				tw = sp.x1 - x
			}
			sc.Add(boxNode("grass", tw, 0.16, 3.26, p.grass, x+tw/2, -0.08, 0))
		}
	}

	// 砖块 / 问号块 / 石块
	for _, d := range blockDefs {
		g.addBlock(d.x, d.y, d.kind, d.item)
	}

	// 水管
	for _, pd := range pipeDefs {
		g.addPipe(pd.x, pd.height)
	}

	// 单向浮空平台（砖块质感）
	for _, pd := range platDefs {
		w := pd.x1 - pd.x0
		cx := (pd.x0 + pd.x1) / 2
		n := game.NewMeshNode("plat", game.NewBox(w, 0.5, 1.4), p.stone)
		n.Pos = game.V3(cx, pd.y-0.25, 0)
		sc.Add(n)
		g.platformSolids = append(g.platformSolids, game.Box2(pd.x0, pd.y-0.5, w, 0.5))
	}

	// 金币
	for _, c := range coinDefs {
		n := buildCoin(p)
		n.Pos = game.V3(c.x, c.y, 0)
		sc.Add(n)
		g.coins = append(g.coins, &coinEnt{node: n, x: c.x, y: c.y})
	}

	// 敌人
	for _, s := range spawnDefs {
		g.addEnemy(s)
	}

	// 旗杆 + 城堡
	g.buildFlagAndCastle()

	// 背景装饰
	if !debugNoBG {
		g.buildBackground()
	}

	// 天空 + 光照
	sc.Sky = game.GradientSky(
		game.RGB(74, 148, 232),
		game.RGB(178, 214, 248),
		game.RGB(226, 240, 250),
	)
	sc.SetAmbientIntensity(0.55)
	sc.AddSun(game.V3(-0.42, -1, -0.55), 1.05)
	sc.AddPointLight(game.V3(60, 12, 8), 40, 0.25)

	g.collectSolids()
}

func (g *gameWorld) addBlock(cx, by float32, kind blockKind, item int) {
	p := g.pal
	var m *game.Material
	switch kind {
	case bkBrick:
		m = p.brick
	case bkQuestion:
		m = p.question
	default:
		m = p.stone
	}
	n := game.NewMeshNode("block", game.NewBox(1, 1, 1), m)
	cy := by + 0.5
	n.Pos = game.V3(cx, cy, 0)
	g.eng.Scene.Add(n)
	g.blocks = append(g.blocks, &block{
		node:  n,
		box:   game.Box2(cx-0.5, by, 1, 1),
		kind:  kind,
		item:  item,
		alive: true,
		baseY: cy,
	})
}

func (g *gameWorld) addPipe(x, h float32) {
	p := g.pal
	body := game.NewMeshNode("pipe", game.NewCylinder(0.62, h, 18), p.pipe)
	body.Pos = game.V3(x, h/2, 0)
	g.eng.Scene.Add(body)
	rim := game.NewMeshNode("piperim", game.NewCylinder(0.80, 0.42, 18), p.pipeRim)
	rim.Pos = game.V3(x, h-0.21, 0)
	g.eng.Scene.Add(rim)
	rim2 := game.NewMeshNode("piperim2", game.NewCylinder(0.72, 0.10, 18), p.pipeRim)
	rim2.Pos = game.V3(x, h+0.16, 0)
	g.eng.Scene.Add(rim2)
	g.staticSolids = append(g.staticSolids, game.Box2(x-0.72, 0, 1.44, h))
}

func (g *gameWorld) addEnemy(s spawnDef) {
	p := g.pal
	var node *game.Node
	var w, h float32
	switch s.kind {
	case enGoomba:
		node = buildGoomba(p)
		w, h = 0.56, 0.56
	case enKoopa:
		node = buildKoopa(p, false)
		w, h = 0.58, 0.74
	default:
		node = buildKoopa(p, true)
		w, h = 0.58, 0.74
	}
	y := s.y
	if y <= 0 {
		y = h/2 + 0.2
	} else {
		y += h/2
	}
	body := game.NewPlatformerBody(s.x, y, w, h)
	body.Gravity = grav
	body.MaxFall = 22
	node.Pos = game.V3(s.x, y-h/2, 0)
	g.eng.Scene.Add(node)
	g.enemies = append(g.enemies, &enemy{
		kind:   s.kind,
		node:   node,
		body:   body,
		alive:  true,
		facing: -1,
	})
}

func (g *gameWorld) buildFlagAndCastle() {
	p := g.pal
	sc := g.eng.Scene
	// 旗杆
	pole := game.NewMeshNode("pole", game.NewCylinder(0.07, 9, 12), p.pole)
	pole.Pos = game.V3(flagX, 4.5, -0.2)
	sc.Add(pole)
	ball := sphereNode("poleball", 0.22, 10, 7, p.button, flagX, 9.1, -0.2)
	sc.Add(ball)
	// 旗子
	flag := boxNode("flag", 0.06, 1.1, 1.6, p.flag, flagX-0.05, 8.2, 0.55)
	sc.Add(flag)
	g.flagNode = flag
	// 旗杆底座
	sc.Add(boxNode("polebase", 1.0, 0.4, 1.0, p.stone, flagX, 0.2, -0.2))
	// 城堡
	castle := buildCastle(p)
	castle.Pos = game.V3(levelRight-6, 0, -2.2)
	sc.Add(castle)
}

func (g *gameWorld) buildBackground() {
	p := g.pal
	sc := g.eng.Scene

	// 远山（视差感：放到很远的 -Z，横向大）
	for i, hd := range []struct {
		x, r, h float32
	}{
		{12, 6.0, 5.6}, {38, 5.5, 5.0}, {64, 7.0, 6.4}, {96, 5.8, 5.2},
		{126, 6.5, 6.0}, {152, 5.5, 5.0}, {178, 6.2, 5.6}, {200, 5.8, 5.2},
	} {
		hill := buildHill(p, hd.r, hd.h)
		hill.Pos = game.V3(hd.x, 0, -21-float32(i%2)*5)
		sc.Add(hill)
	}

	// 云
	for i, cd := range []struct {
		x, y, z float32
		s       float32
	}{
		{6, 6.2, -20, 1.2}, {22, 7.4, -26, 1.6}, {40, 6.4, -18, 1.0},
		{58, 7.8, -28, 1.8}, {76, 6.8, -22, 1.3}, {94, 7.6, -30, 1.7},
		{112, 6.3, -19, 1.1}, {130, 7.5, -27, 1.5}, {148, 6.6, -21, 1.2},
		{166, 7.9, -29, 1.8}, {184, 6.9, -23, 1.4},
	} {
		c := buildCloud(p)
		c.Pos = game.V3(cd.x, cd.y, cd.z)
		c.Scl = game.V3(cd.s, cd.s, cd.s)
		if i%3 == 1 {
			g.clouds = append(g.clouds, &cloudEnt{node: c, baseX: cd.x, speed: 0.15 + float32(i%4)*0.05})
		}
		sc.Add(c)
	}

	// 灌木 / 草丛
	for _, bx := range []float32{2, 16, 30, 44, 58, 72, 88, 102, 118, 134, 150, 166, 180, 192} {
		b := buildBush(p)
		b.Pos = game.V3(bx, 0, -1.7)
		sc.Add(b)
	}
}

// collectSolids 收集本帧参与碰撞的实心盒与单向平台。
func (g *gameWorld) collectSolids() {
	g.solidList = g.solidList[:0]
	for _, sp := range groundSpans {
		g.solidList = append(g.solidList, game.Box2(sp.x0, -1.3, sp.x1-sp.x0, 1.3))
	}
	g.solidList = append(g.solidList, g.staticSolids...)
	for _, b := range g.blocks {
		if b.alive {
			g.solidList = append(g.solidList, b.box)
		}
	}
	g.oneWay = g.oneWay[:0]
	g.oneWay = append(g.oneWay, g.platformSolids...)
}

// groundAt 返回 x 处地面高度（无地面返回 -100）。
func (g *gameWorld) groundAt(x float32) float32 {
	for _, sp := range groundSpans {
		if x >= sp.x0 && x <= sp.x1 {
			return 0
		}
	}
	return -100
}

// solidAt 点 (x,y) 是否在实心块里。
func (g *gameWorld) solidAt(x, y float32) bool {
	pt := game.Box2(x-0.02, y-0.02, 0.04, 0.04)
	for _, s := range g.solidList {
		if s.Overlaps(pt) {
			return true
		}
	}
	return false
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

func signf(v float32) float32 {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

func expApproach(cur, target, rate, dt float32) float32 {
	k := 1 - float32(math.Exp(-float64(rate*dt)))
	return cur + (target-cur)*k
}
