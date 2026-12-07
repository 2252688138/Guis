package main

import (
	"math"

	"github.com/2252688138/Guis/game"
)

// —— 手感常量（米 / 秒）——
// 跳跃高度 v²/(2g) = 20²/(2*58) ≈ 3.45m：能跳上 ≤3.0m 的台子/水管，
// 从地面跳时角色中心 0.5+3.45=3.95m，配合 0.72m 拾取半径可吃到 y≤4.6 的金币。
const (
	grav    = -58.0
	jumpV   = 20.0
	maxWalk = 5.4
	maxRun  = 8.4
	accelG  = 48.0
	accelA  = 30.0
)

const (
	stPlay = iota
	stDead
	stWin
)

type cloudEnt struct {
	node  *game.Node
	baseX float32
	speed float32
}

// popText 世界坐标上的飘字（+200 / +100）。
type popText struct {
	wx, wy float32
	tex    *game.Texture
	w, h   float32
	life   float32
}

// poof 碎块 / 弹出金币之类的瞬时特效。
type poof struct {
	node *game.Node
	vx   float32
	vy   float32
	life float32
	vrot float32
}

type player struct {
	rig     *marioRig
	body    *game.PlatformerBody
	shadow  *game.Node
	facing  float32
	big     bool
	anim    float32
	coyote  float32
	jumpBuf float32
	jumping bool
	invuln  float32
	dead    bool
	deadT   float32
}

// gameWorld 整个游戏的状态机（实现 game.Game）。
type gameWorld struct {
	eng   *game.Engine
	pal   *palette
	batch *game.SpriteBatch
	hud   *hudText
	sfx   *sfxBank

	player *player

	blocks  []*block
	coins   []*coinEnt
	enemies []*enemy
	items   []*itemEnt
	poofs   []*poof
	pops    []*popText
	clouds  []*cloudEnt

	flagNode *game.Node

	staticSolids   []game.AABB2
	platformSolids []game.AABB2
	solidList      []game.AABB2
	oneWay         []game.AABB2

	camX, camY float32

	score     int
	coinCount int
	lives     int
	timeLeft  float32

	state      int
	stateT     float32
	paused     bool
	tipsOff    bool
	tipT       float32
	muted      bool
	jumpQueued bool
	flash      float32
	banner     string
	bannerT    float32

	started bool
}

func newGame(eng *game.Engine) *gameWorld {
	g := &gameWorld{
		eng:      eng,
		pal:      newPalette(),
		batch:    game.NewSpriteBatch(),
		hud:      newHUDText(),
		sfx:      &sfxBank{},
		lives:    3,
		camX:     camMinX,
		camY:     camBaseY,
		timeLeft: 300,
	}
	return g
}

// —— game.Game 接口 ——

func (g *gameWorld) Init(w *game.World) {
	if g.started {
		return
	}
	g.started = true
	g.buildLevel()
	g.spawnPlayer()
	g.eng.Renderer.SetSprite2D(g.batch)
	eng := g.eng
	eng.Renderer.Post = &game.PostFX{Contrast: 1, Saturation: 1, Gamma: 1, Vignette: 0.26}
	g.sfx = newSFXBank()
	g.updateCamera(0.016)
}

func (g *gameWorld) Update(dt float32) {
	if !g.started {
		return
	}
	g.readInput()

	switch g.state {
	case stDead:
		g.stateT += dt
		if g.stateT > 1.7 {
			g.respawn()
		}
	case stWin:
		g.stateT += dt
		if g.stateT > 4.2 {
			g.restartLevel()
		}
	}

	if g.state == stPlay && !g.paused {
		g.timeLeft -= dt
		if g.timeLeft <= 0 {
			g.timeLeft = 0
			g.killPlayer()
		}
	}

	g.updateCamera(dt)
	g.updateAnim(dt)
	g.updateBlocks(dt)
	g.updateCoins(dt)
	g.updatePoofs(dt)
	g.updateClouds(dt)
	g.updateFlash(dt)
}

func (g *gameWorld) FixedUpdate(step float32) {
	if !g.started || g.paused {
		return
	}
	g.collectSolids()

	switch g.state {
	case stPlay:
		g.stepPlayer(step)
		g.stepEnemies(step)
		g.stepItems(step)
		g.checkPickups()
		g.checkEnemies()
	case stDead:
		// 死亡抛物线（不参与地面碰撞）
		g.player.body.Step(step, nil, nil)
	case stWin:
		g.stepEnemies(step)
	}
}

func (g *gameWorld) Draw(sc *game.Scene) {
	g.syncNodes()
	if g.batch != nil {
		g.batch.Clear()
		g.drawHUD()
	}
}

// —— 输入 ——

func (g *gameWorld) readInput() {
	in := g.eng.Input
	if in == nil {
		return
	}
	if in.KeyDown("a") || in.KeyDown("d") || in.KeyDown("space") || in.KeyDown("arrowleft") || in.KeyDown("arrowright") {
		g.tipsOff = true
	}
	if in.KeyPressed("p") || in.KeyPressed("escape") {
		g.paused = !g.paused
	}
	if in.KeyPressed("r") {
		g.restartLevel()
	}
	if in.KeyPressed("m") {
		g.muted = g.sfx.toggleMute()
	}
	if g.state == stPlay && !g.paused {
		if in.KeyPressed("space") || in.KeyPressed("arrowup") || in.KeyPressed("w") || in.KeyPressed("z") {
			g.jumpQueued = true
		}
	}
}

// —— 玩家 ——

func (g *gameWorld) spawnPlayer() {
	p := g.player
	if p == nil {
		rig := buildMario(g.pal)
		g.eng.Scene.Add(rig.root)
		sh := ellipNode("pshadow", 0.44, 1, 0.05, 1, 12, 6, g.pal.shadow, 0, 0.03, 0.4)
		g.eng.Scene.Add(sh)
		p = &player{rig: rig, shadow: sh, facing: 1}
		g.player = p
	}
	body := game.NewPlatformerBody(4, 1.4, 0.66, 1.0)
	body.Gravity = grav
	body.MaxFall = 24
	p.body = body
	p.big = false
	p.dead = false
	p.deadT = 0
	p.invuln = 0
	p.jumping = false
	g.jumpQueued = false
	g.jumpQueued = false
	p.facing = 1
}

func (g *gameWorld) stepPlayer(step float32) {
	p := g.player
	in := g.eng.Input

	dir := float32(0)
	run := false
	if in != nil {
		if in.KeyDown("a") || in.KeyDown("arrowleft") {
			dir -= 1
		}
		if in.KeyDown("d") || in.KeyDown("arrowright") {
			dir += 1
		}
		run = in.KeyDown("shift") || in.KeyDown("x")
	}

	// 水平加速 / 摩擦
	maxSp := float32(maxWalk)
	if run {
		maxSp = maxRun
	}
	if dir != 0 {
		acc := float32(accelG)
		if !p.body.Grounded {
			acc = accelA
		}
		p.body.Vel.X += dir * acc * step
		p.body.Vel.X = clampf(p.body.Vel.X, -maxSp, maxSp)
		if absf(p.body.Vel.X) < 0.4 && !p.body.Grounded {
			p.body.Vel.X = dir * 0.4
		}
		p.facing = dir
	} else {
		rate := float32(16)
		if !p.body.Grounded {
			rate = 2.5
		}
		p.body.Vel.X = expApproach(p.body.Vel.X, 0, rate, step)
	}

	// 土狼时间
	if p.body.Grounded {
		p.coyote = 0.10
	} else {
		p.coyote -= step
	}

	jumpHeld := in != nil && (in.KeyDown("space") || in.KeyDown("arrowup") || in.KeyDown("w") || in.KeyDown("z"))
	if g.jumpQueued {
		g.jumpQueued = false
		if p.coyote > 0 {
			g.doJump()
		} else {
			p.jumpBuf = 0.14
		}
	}
	if p.jumpBuf > 0 {
		p.jumpBuf -= step
		if p.coyote > 0 {
			g.doJump()
		}
	}
	// 可变跳跃高度：松手立刻削掉上升速度
	if p.jumping && p.body.Vel.Y > 0 && !jumpHeld {
		p.body.Vel.Y *= 0.42
		p.jumping = false
	}
	if p.body.Vel.Y <= 0 {
		p.jumping = false
	}

	p.body.Step(step, g.solidList, g.oneWay)

	if p.body.HitCeiling {
		g.bumpBlocks()
	}

	// 掉坑
	if p.body.Pos.Y < -3.2 {
		g.killPlayer()
	}

	// 通关判定
	if p.body.Pos.X > flagX-0.5 {
		g.winLevel()
	}
}

func (g *gameWorld) doJump() {
	p := g.player
	p.body.Vel.Y = jumpV
	p.body.Grounded = false
	p.coyote = 0
	p.jumpBuf = 0
	p.jumping = true
	g.sfx.play(g.sfx.jump, 0.45)
}

// bumpBlocks 顶到天花板时找脚下方块触发。
func (g *gameWorld) bumpBlocks() {
	p := g.player
	px := p.body.Pos.X
	top := p.body.Top()
	for _, b := range g.blocks {
		if !b.alive {
			continue
		}
		cx := (b.box.Min.X + b.box.Max.X) / 2
		if absf(cx-px) > 0.78 {
			continue
		}
		if b.box.Min.Y < top-0.30 || b.box.Min.Y > top+0.42 {
			continue
		}
		g.hitBlock(b)
		return
	}
}

func (g *gameWorld) hitBlock(b *block) {
	if b.bump > 0 && b.kind != bkQuestion {
		return
	}
	b.bump = 0.16
	g.sfx.play(g.sfx.bump, 0.5)
	cx := (b.box.Min.X + b.box.Max.X) / 2
	top := b.box.Max.Y

	switch b.kind {
	case bkQuestion:
		if b.used {
			return
		}
		b.used = true
		b.node.Material = g.pal.stone
		switch b.item {
		case itemMush:
			g.spawnMushroom(cx, top)
			g.addScore(1000)
		default:
			g.coinCount++
			g.addScore(200)
			g.spawnCoinPoof(cx, top+0.4)
		}
	case bkBrick:
		if g.player.big {
			b.alive = false
			b.node.Visible = false
			g.spawnPoof(cx, (b.box.Min.Y+b.box.Max.Y)/2, g.pal.brick)
			g.addScore(50)
		} else {
			// 小马里奥：砖块只是弹一下
		}
	default:
		// 石块不动
	}
}

// —— 敌人 ——

func (g *gameWorld) stepEnemies(step float32) {
	for _, e := range g.enemies {
		if e.squash > 0 {
			e.squash -= step
			if e.squash <= 0 && !e.alive {
				e.node.Visible = false
			}
			continue
		}
		if !e.alive {
			continue
		}
		// 只推进镜头附近与右侧的敌人
		if e.body.Pos.X < g.camX-26 || e.body.Pos.X > g.camX+30 {
			continue
		}
		speed := float32(1.7)
		switch e.kind {
		case enKoopa:
			speed = 1.5
		case enKoopaRed:
			speed = 2.3
		}
		if e.shell {
			speed = absf(e.kick)
			e.facing = signf(e.kick)
			if speed < 0.1 {
				speed = 0
				e.facing = 0
			}
		}
		e.body.Vel.X = e.facing * speed
		e.body.Step(step, g.solidList, g.oneWay)
		if e.body.HitWall {
			e.facing = -e.facing
			if e.shell {
				e.kick = -e.kick
			}
		}
		// 悬崖回转（龟壳被踢时不回转）
		if e.body.Grounded && !e.shell && e.facing != 0 {
			ax := e.body.Pos.X + e.facing*0.5
			if !g.solidAt(ax, e.body.Bottom()-0.15) && g.groundAt(ax) < -10 {
				e.facing = -e.facing
			}
		}
		if e.body.Pos.Y < -6 {
			e.alive = false
			e.node.Visible = false
		}
	}
}

func (g *gameWorld) checkEnemies() {
	p := g.player
	pb := p.body.Box()
	for _, e := range g.enemies {
		if !e.alive || e.squash > 0 {
			continue
		}
		eb := e.body.Box()
		if !pb.Overlaps(eb) {
			continue
		}
		// 从上方踩下：下落中且脚底在敌人上半部
		fromTop := p.body.Vel.Y < 0.5 && p.body.Bottom() > eb.Max.Y-0.38 && p.body.Pos.Y > e.body.Pos.Y
		if fromTop {
			g.stompEnemy(e)
		} else if e.shell && absf(e.kick) < 0.2 {
			// 踢静止的龟壳
			kickDir := signf(e.body.Pos.X - p.body.Pos.X)
			if kickDir == 0 {
				kickDir = p.facing
			}
			e.kick = kickDir * 9
			e.facing = kickDir
			g.addScore(100)
		} else {
			g.hurtPlayer()
		}
	}
}

func (g *gameWorld) stompEnemy(e *enemy) {
	p := g.player
	p.body.Vel.Y = 11.2
	p.jumping = false
	g.addScore(100)
	g.sfx.play(g.sfx.stomp, 0.55)

	switch e.kind {
	case enGoomba:
		e.alive = false
		e.squash = 0.35
		e.node.Scl = game.V3(1.15, 0.22, 1.15)
		e.node.Pos = game.V3(e.body.Pos.X, 0.06, e.node.Pos.Z)
		g.spawnScorePop(e.body.Pos.X, e.body.Pos.Y+0.6, "100")
	default:
		if e.shell {
			kickDir := signf(e.body.Pos.X - p.body.Pos.X)
			if kickDir == 0 {
				kickDir = p.facing
			}
			e.kick = kickDir * 9
			e.facing = kickDir
		} else {
			e.shell = true
			e.kick = 0
			e.facing = 0
			e.node.Scl = game.V3(1.0, 0.6, 1.0)
			e.node.Find("head").Visible = false
			e.node.Find("footL").Visible = false
			e.node.Find("footR").Visible = false
		}
		g.spawnScorePop(e.body.Pos.X, e.body.Pos.Y+0.7, "200")
	}
}

func (g *gameWorld) hurtPlayer() {
	p := g.player
	if p.invuln > 0 {
		return
	}
	if p.big {
		p.big = false
		p.body.Size = game.V2(0.66, 1.0)
		p.body.Pos.Y -= 0.3
		p.invuln = 1.6
		g.flash = 0.35
		g.sfx.play(g.sfx.stomp, 0.5)
		return
	}
	g.killPlayer()
}

func (g *gameWorld) killPlayer() {
	if g.state == stDead {
		return
	}
	g.state = stDead
	g.stateT = 0
	p := g.player
	p.dead = true
	p.deadT = 0
	p.body.Vel = game.V2(0, 11)
	p.body.Gravity = grav
	g.sfx.play(g.sfx.die, 0.6)
	g.lives--
}

func (g *gameWorld) respawn() {
	if g.lives <= 0 {
		g.banner = "GAME OVER"
		g.bannerT = 2.4
		g.lives = 3
		g.score = 0
		g.coinCount = 0
		g.timeLeft = 300
		g.resetLevelEntities()
	} else {
		g.resetLevelEntities()
		g.timeLeft = 300
	}
	g.state = stPlay
	g.stateT = 0
	px := clampf(g.camX-2, camMinX, camMaxX)
	g.spawnPlayer()
	g.player.body.Pos = game.V2(px, 1.4)
	g.player.invuln = 1.2
}

func (g *gameWorld) winLevel() {
	if g.state == stWin {
		return
	}
	g.state = stWin
	g.stateT = 0
	g.banner = "COURSE CLEAR!"
	g.bannerT = 3.6
	g.addScore(2000 + int(g.timeLeft)*10)
	g.sfx.play(g.sfx.win, 0.6)
	g.player.body.Vel = game.V2(0, 0)
}

func (g *gameWorld) restartLevel() {
	g.score = 0
	g.coinCount = 0
	g.lives = 3
	g.timeLeft = 300
	g.state = stPlay
	g.stateT = 0
	g.paused = false
	g.banner = ""
	g.bannerT = 0
	g.resetLevelEntities()
	g.spawnPlayer()
	g.camX = camMinX
	g.camY = camBaseY
}

// resetLevelEntities 让砖块 / 金币 / 敌人回到初始状态。
func (g *gameWorld) resetLevelEntities() {
	for _, b := range g.blocks {
		b.alive = true
		b.used = false
		b.bump = 0
		b.node.Visible = true
		b.node.Pos = game.V3(b.node.Pos.X, b.baseY, 0)
		if b.kind == bkQuestion {
			b.node.Material = g.pal.question
		}
	}
	for i, e := range g.enemies {
		e.alive = true
		e.squash = 0
		e.shell = false
		e.kick = 0
		e.facing = -1
		e.node.Visible = true
		e.node.Scl = game.V3(1, 1, 1)
		if n := e.node.Find("head"); n != nil {
			n.Visible = true
		}
		if n := e.node.Find("footL"); n != nil {
			n.Visible = true
		}
		if n := e.node.Find("footR"); n != nil {
			n.Visible = true
		}
		if i < len(spawnDefs) {
			s := spawnDefs[i]
			y := float32(0.2) + e.body.Size.Y/2
			if s.y > 0 {
				y = s.y + e.body.Size.Y/2
			}
			e.body.Pos = game.V2(s.x, y)
			e.body.Vel = game.V2(0, 0)
		}
	}
	for _, c := range g.coins {
		c.got = false
		c.node.Visible = true
	}
	for _, it := range g.items {
		it.alive = false
		it.node.Visible = false
	}
	for _, pf := range g.poofs {
		pf.node.Visible = false
	}
	g.poofs = g.poofs[:0]
	g.pops = g.pops[:0]
	g.items = g.items[:0]
	g.flash = 0
}

// —— 拾取 / 道具 ——

func (g *gameWorld) checkPickups() {
	p := g.player
	px, py := p.body.Pos.X, p.body.Pos.Y
	for _, c := range g.coins {
		if c.got {
			continue
		}
		if absf(c.x-px) < 0.6 && absf(c.y-py) < 0.72 {
			c.got = true
			c.node.Visible = false
			g.coinCount++
			g.addScore(200)
			g.sfx.play(g.sfx.coin, 0.5)
			g.spawnScorePop(c.x, c.y+0.4, "200")
		}
	}
	for _, it := range g.items {
		if !it.alive {
			continue
		}
		ib := it.body.Box()
		if p.body.Box().Overlaps(ib) {
			it.alive = false
			it.node.Visible = false
			g.growPlayer()
			g.addScore(1000)
		}
	}
}

func (g *gameWorld) growPlayer() {
	p := g.player
	if p.big {
		return
	}
	p.big = true
	p.body.Size = game.V2(0.78, 1.6)
	p.body.Pos.Y += 0.3
	g.flash = 0.28
	g.sfx.play(g.sfx.power, 0.55)
}

func (g *gameWorld) stepItems(step float32) {
	for _, it := range g.items {
		if !it.alive {
			continue
		}
		if it.state == 0 {
			it.body.Pos.Y += 2.0 * step
			if it.body.Pos.Y >= it.targetY {
				it.body.Pos.Y = it.targetY
				it.state = 1
				it.dir = 1
			}
			continue
		}
		it.body.Vel.X = it.dir * 2.6
		it.body.Step(step, g.solidList, g.oneWay)
		if it.body.HitWall {
			it.dir = -it.dir
		}
		if it.body.Pos.Y < -6 {
			it.alive = false
			it.node.Visible = false
		}
	}
}

func (g *gameWorld) spawnMushroom(x, y float32) {
	n := buildMushroom(g.pal)
	n.Pos = game.V3(x, y-0.4, 0)
	g.eng.Scene.Add(n)
	b := game.NewPlatformerBody(x, y-0.4, 0.5, 0.5)
	b.Gravity = grav
	b.MaxFall = 20
	g.items = append(g.items, &itemEnt{
		node:    n,
		body:    b,
		state:   0,
		targetY: y + 0.34,
		alive:   true,
		dir:     1,
	})
}

func (g *gameWorld) spawnCoinPoof(x, y float32) {
	n := buildCoin(g.pal)
	n.Pos = game.V3(x, y, 0)
	g.eng.Scene.Add(n)
	g.poofs = append(g.poofs, &poof{node: n, vy: 7.5, life: 0.55, vrot: 14})
}

func (g *gameWorld) spawnPoof(x, y float32, m *game.Material) {
	for i := 0; i < 6; i++ {
		n := game.NewMeshNode("debris", game.NewBox(0.22, 0.22, 0.22), m)
		n.Pos = game.V3(x, y, 0)
		g.eng.Scene.Add(n)
		g.poofs = append(g.poofs, &poof{
			node: n,
			vx:   (float32(i%3) - 1) * 2.6,
			vy:   5.5 + float32(i%4)*1.6,
			life: 1.0,
			vrot: 7 + float32(i)*2,
		})
	}
}

func (g *gameWorld) spawnScorePop(x, y float32, txt string) {
	tex, w, h := g.hud.tex(txt, game.RGB(255, 245, 200))
	g.pops = append(g.pops, &popText{wx: x, wy: y, tex: tex, w: w, h: h, life: 0.9})
}

func (g *gameWorld) updatePoofs(dt float32) {
	live := g.poofs[:0]
	for _, pf := range g.poofs {
		pf.life -= dt
		if pf.life <= 0 {
			pf.node.Visible = false
			continue
		}
		pf.vy -= 26 * dt
		pf.node.Pos.X += pf.vx * dt
		pf.node.Pos.Y += pf.vy * dt
		pf.node.Rot.X += pf.vrot * dt
		pf.node.Rot.Z += pf.vrot * 0.7 * dt
		pf.node.Scl = game.V3(1, 1, 1)
		live = append(live, pf)
	}
	g.poofs = live

	pl := g.pops[:0]
	for _, pt := range g.pops {
		pt.life -= dt
		pt.wy += 1.6 * dt
		if pt.life > 0 {
			pl = append(pl, pt)
		}
	}
	g.pops = pl
}

// updateBlocks 推进方块被顶起的回弹动画（按真实 dt，不依赖帧率）。
func (g *gameWorld) updateBlocks(dt float32) {
	for _, b := range g.blocks {
		if b.bump > 0 {
			b.bump -= dt
			if b.bump < 0 {
				b.bump = 0
			}
		}
	}
}

func (g *gameWorld) updateCoins(dt float32) {	spin := dt * 3.4
	for _, c := range g.coins {
		if c.got {
			continue
		}
		c.node.Rot.Y += spin
	}
	for _, pf := range g.poofs {
		pf.node.Rot.Y += dt * 12
	}
}

func (g *gameWorld) updateClouds(dt float32) {
	for _, c := range g.clouds {
		c.node.Pos.X += c.speed * dt
		if c.node.Pos.X > c.baseX+30 {
			c.node.Pos.X = c.baseX - 30
		}
	}
}

func (g *gameWorld) updateFlash(dt float32) {
	if g.flash > 0 {
		g.flash -= dt
		if g.flash < 0 {
			g.flash = 0
		}
	}
	if post := g.eng.Renderer.Post; post != nil {
		if g.flash > 0 {
			post.On = true
			post.Flash = game.Color(230, 60, 50, uint8(120*g.flash/0.35))
		} else {
			post.On = false
			post.Flash = game.RGBA{}
		}
	}
	if g.bannerT > 0 {
		g.bannerT -= dt
	}
}

// —— 相机 ——

func (g *gameWorld) updateCamera(dt float32) {
	p := g.player
	cam := g.eng.Camera
	if cam == nil {
		return
	}
	if p != nil && p.body != nil {
		tx := clampf(p.body.Pos.X+p.facing*1.9, camMinX, camMaxX)
		g.camX = expApproach(g.camX, tx, 6.0, dt)
		ty := float32(camBaseY)
		if py := p.body.Pos.Y; py > 3.0 {
			ty += (py - 3.0) * 0.42
			if ty > 8.4 {
				ty = 8.4
			}
		}
		g.camY = expApproach(g.camY, ty, 4.2, dt)
	}
	cam.Pos = game.V3(g.camX, g.camY, camZ)
	cam.Target = game.V3(g.camX, g.camY, 0)
	cam.Up = game.V3(0, 1, 0)
	cam.FOVY = 45 // 注意：Camera.Proj 内部会对 FOVY 再做 Radians，这里传角度
	cam.Near = 0.1
	cam.Far = 140
}

// —— 动画 ——

func (g *gameWorld) updateAnim(dt float32) {
	p := g.player
	if p == nil || p.rig == nil || p.body == nil {
		return
	}
	rig := p.rig
	speed := absf(p.body.Vel.X)
	grounded := p.body.Grounded

	if !grounded {
		rig.hipL.Rot.X = -0.55
		rig.hipR.Rot.X = 0.40
		rig.armL.Rot.X = -2.3
		rig.armR.Rot.X = -2.3
		rig.armL.Rot.Z = 0.25
		rig.armR.Rot.Z = -0.25
		rig.head.Rot.X = -0.06
	} else if speed > 0.35 {
		p.anim += dt * (3.0 + speed*1.15)
		sw := float32(math.Sin(float64(p.anim) * 3.4))
		amp := clampf(0.30+speed*0.085, 0.30, 0.95)
		rig.hipL.Rot.X = sw * amp
		rig.hipR.Rot.X = -sw * amp
		rig.armL.Rot.X = -sw * amp * 0.85
		rig.armR.Rot.X = sw * amp * 0.85
		rig.armL.Rot.Z = 0
		rig.armR.Rot.Z = 0
		rig.head.Rot.X = 0
	} else {
		p.anim += dt
		b := float32(math.Sin(float64(p.anim)*2.4)) * 0.05
		rig.hipL.Rot.X = 0
		rig.hipR.Rot.X = 0
		rig.armL.Rot.X = 0.06 + b
		rig.armR.Rot.X = 0.06 - b
		rig.armL.Rot.Z = 0
		rig.armR.Rot.Z = 0
		rig.head.Rot.X = 0
	}

	// 受伤闪烁
	inv := p.invuln > 0
	if inv {
		p.invuln -= dt
		blink := int(p.invuln*14)%2 == 0
		rig.root.Visible = !blink
	} else {
		rig.root.Visible = true
	}
}

// syncNodes 把逻辑坐标写进场景节点。
func (g *gameWorld) syncNodes() {
	if g.player != nil && g.player.body != nil && g.player.rig != nil {
		p := g.player
		bottom := p.body.Bottom()
		sc := float32(0.625)
		if p.big {
			sc = 1.0
		}
		rotY := p.facing * 1.22 // 3/4 侧视：面朝行进方向、轻微刁镜头
		p.rig.root.Pos = game.V3(p.body.Pos.X, bottom, 0)
		p.rig.root.Rot.Y = rotY
		p.rig.root.Scl = game.V3(sc, sc, sc)

		// 假阴影：贴地、随高度缩小
		hgt := clampf(bottom, 0, 8)
		k := clampf(1-hgt*0.09, 0.35, 1)
		p.shadow.Pos = game.V3(p.body.Pos.X, 0.035, 0)
		p.shadow.Scl = game.V3(1.0*k, 0.05, 1.0*k)
		p.shadow.Visible = p.body.Pos.Y > -2
	}

	for _, e := range g.enemies {
		if !e.alive && e.squash <= 0 {
			e.node.Visible = false
			continue
		}
		e.node.Pos = game.V3(e.body.Pos.X, e.body.Bottom(), 0)
		e.node.Rot.Y = e.facing * 1.22
		if e.squash > 0 {
			e.node.Pos.Y = 0.02
		}
	}

	for _, it := range g.items {
		if !it.alive {
			continue
		}
		it.node.Pos = game.V3(it.body.Pos.X, it.body.Bottom(), 0)
	}

	for _, b := range g.blocks {
		if !b.alive {
			continue
		}
		y := b.baseY
		if b.bump > 0 {
			k := b.bump / 0.16
			y += float32(math.Sin(float64((1-k)*math.Pi))) * 0.28
		}
		b.node.Pos = game.V3(b.node.Pos.X, y, 0)
	}
}

func (g *gameWorld) addScore(v int) {
	g.score += v
	if g.score < 0 {
		g.score = 0
	}
	if g.score > 9999999 {
		g.score = 9999999
	}
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
