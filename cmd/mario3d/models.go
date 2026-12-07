package main

import "github.com/2252688138/Guis/game"

func matOf(c game.RGBA, shade game.ShadeModel) *game.Material {
	return game.DefaultMaterial().WithColor(c).WithShade(shade)
}

func matTexOf(t *game.Texture, shade game.ShadeModel) *game.Material {
	m := game.DefaultMaterial().WithTexture(t).WithShade(shade)
	m.Nearest = true
	return m
}

// palette 全局材质表（整套关卡共享）。
type palette struct {
	// 马里奥
	skin, skinDark, shirt, overall, shoe, glove, hair, eyeWhite, pupil, button *game.Material
	// 焕焕与乌龟
	gBody, gFoot, gFace, gPupil *game.Material
	kShell, kBelly, kHead, kFoot *game.Material
	// 场景
	brick, question, stone, grass, dirt, pipe, pipeRim, coin, pole *game.Material
	// 装饰
	cloud, hill, bush, flag, castle, castleRoof *game.Material
	// 阴影
	shadow *game.Material
}

func newPalette() *palette {
	const flat = game.ShadeFlat
	const phong = game.ShadePhong
	p := &palette{}
	// —— 马里奥：红帽子、红衬衫、蓝背带裤、白手套、棕靴子
	p.skin = matOf(game.RGB(248, 200, 148), phong)
	p.skinDark = matOf(game.RGB(230, 178, 126), phong)
	p.shirt = matOf(game.RGB(226, 58, 47), phong)
	p.overall = matOf(game.RGB(48, 92, 214), phong)
	p.shoe = matOf(game.RGB(108, 62, 30), phong)
	p.glove = matOf(game.RGB(248, 248, 248), phong)
	p.hair = matOf(game.RGB(38, 30, 26), phong)
	p.eyeWhite = matOf(game.RGB(252, 252, 252), flat)
	p.pupil = matOf(game.RGB(24, 34, 60), flat)
	p.button = matOf(game.RGB(246, 202, 70), phong)
	// —— 焕焕（栗宝宝）
	p.gBody = matOf(game.RGB(156, 92, 46), phong)
	p.gFoot = matOf(game.RGB(72, 42, 22), flat)
	p.gFace = matOf(game.RGB(246, 240, 226), flat)
	p.gPupil = matOf(game.RGB(30, 24, 20), flat)
	// —— 乌龟
	p.kShell = matOf(game.RGB(46, 168, 74), phong)
	p.kBelly = matOf(game.RGB(246, 214, 108), phong)
	p.kHead = matOf(game.RGB(232, 200, 96), phong)
	p.kFoot = matOf(game.RGB(246, 190, 70), flat)
	// —— 场景
	p.brick = matTexOf(texBrick(), flat)
	p.question = matTexOf(texQuestion(), flat)
	p.stone = matTexOf(texStone(), flat)
	p.grass = matTexOf(texGrass(), flat)
	p.dirt = matTexOf(texDirt(), flat)
	p.pipe = matTexOf(texPipe(), flat)
	p.pipeRim = matTexOf(texPipe(), flat)
	p.coin = matOf(game.RGB(255, 206, 58), phong)
	p.pole = matOf(game.RGB(198, 206, 214), phong)
	// —— 装饰：云用无光照，山丘/灌木用平光
	p.cloud = matOf(game.RGB(252, 253, 255), game.ShadeUnlit)
	p.hill = matOf(game.RGB(96, 178, 72), game.ShadeUnlit)
	p.bush = matOf(game.RGB(74, 162, 64), game.ShadeFlat)
	p.flag = matOf(game.RGB(226, 58, 47), game.ShadeFlat)
	p.castle = matOf(game.RGB(196, 150, 106), game.ShadeFlat)
	p.castleRoof = matOf(game.RGB(186, 62, 48), game.ShadeFlat)
	p.shadow = matOf(game.RGB(38, 74, 42), game.ShadeUnlit)
	return p
}

// —— 小工具：建节点 ——

func boxNode(name string, w, h, d float32, m *game.Material, x, y, z float32) *game.Node {
	n := game.NewMeshNode(name, game.NewBox(w, h, d), m)
	n.Pos = game.V3(x, y, z)
	return n
}

func sphereNode(name string, r float32, seg, rings int, m *game.Material, x, y, z float32) *game.Node {
	n := game.NewMeshNode(name, game.NewSphere(r, seg, rings), m)
	n.Pos = game.V3(x, y, z)
	return n
}

func ellipNode(name string, r, sx, sy, sz float32, seg, rings int, m *game.Material, x, y, z float32) *game.Node {
	n := sphereNode(name, r, seg, rings, m, x, y, z)
	n.Scl = game.V3(sx, sy, sz)
	return n
}

// marioRig 马里奥模型的骨骼（用节点层级做动画）。
type marioRig struct {
	root       *game.Node
	hipL, hipR *game.Node
	armL, armR *game.Node
	head       *game.Node
}

// buildMario 拼一个低模马里奥（局部坐标：脚底 y=0，总高约 1.69）。
func buildMario(p *palette) *marioRig {
	r := &marioRig{root: game.NewNode("mario")}

	mkLeg := func(side float32, name string) *game.Node {
		hip := game.NewNode(name)
		hip.Pos = game.V3(0.14*side, 0.52, 0)
		hip.Add(
			boxNode("thigh", 0.21, 0.34, 0.25, p.overall, 0, -0.17, 0),
			boxNode("shoe", 0.27, 0.15, 0.40, p.shoe, 0, -0.40, 0.06),
		)
		return hip
	}
	r.hipL = mkLeg(-1, "hipL")
	r.hipR = mkLeg(1, "hipR")

	mkArm := func(side float32, name string) *game.Node {
		sh := game.NewNode(name)
		sh.Pos = game.V3(0.35*side, 1.02, 0)
		sh.Add(
			boxNode("upper", 0.17, 0.28, 0.21, p.shirt, 0, -0.14, 0),
			boxNode("fore", 0.15, 0.24, 0.19, p.skin, 0, -0.36, 0),
			ellipNode("glove", 0.12, 1, 1, 1, 8, 5, p.glove, 0,-0.52, 0),
		)
		return sh
	}
	r.armL = mkArm(-1, "armL")
	r.armR = mkArm(1, "armR")

	// 躯干：下蓝裤 + 上红衫 + 背带 + 金黄纽扣
	torso := game.NewNode("torso")
	torso.Add(
		boxNode("pelvis", 0.56, 0.34, 0.38, p.overall, 0, 0.66, 0),
		boxNode("chest", 0.60, 0.34, 0.40, p.shirt, 0, 0.98, 0),
		boxNode("strapL", 0.11, 0.36, 0.06, p.overall, -0.17, 0.99, 0.205),
		boxNode("strapR", 0.11, 0.36, 0.06, p.overall, 0.17, 0.99, 0.205),
		sphereNode("buttonL", 0.045, 6, 4, p.button, -0.17, 0.83, 0.235),
		sphereNode("buttonR", 0.045, 6, 4, p.button, 0.17, 0.83, 0.235),
		boxNode("neck", 0.18, 0.12, 0.18, p.skinDark, 0, 1.16, 0),
	)

	// 头部
	head := game.NewNode("head")
	head.Pos = game.V3(0, 1.38, 0)
	head.Add(
		ellipNode("skull", 0.26, 1.0, 0.88, 0.98, 12, 8, p.skin, 0, 0, 0),
		ellipNode("nose", 0.095, 1, 1, 1, 8, 6, p.skinDark, 0, -0.035, 0.245),
		ellipNode("eyeWL", 0.07, 1, 1.15, 0.75, 8, 6, p.eyeWhite, -0.09, 0.055, 0.205),
		ellipNode("eyeWR", 0.07, 1, 1.15, 0.75, 8, 6, p.eyeWhite, 0.09, 0.055, 0.205),
		ellipNode("pupilL", 0.04, 1, 1, 1, 6, 4, p.pupil, -0.09, 0.05, 0.252),
		ellipNode("pupilR", 0.04, 1, 1, 1, 6, 4, p.pupil, 0.09, 0.05, 0.252),
		boxNode("browL", 0.12, 0.05, 0.07, p.hair, -0.10, 0.145, 0.222),
		boxNode("browR", 0.12, 0.05, 0.07, p.hair, 0.10, 0.145, 0.222),
		boxNode("moustache", 0.34, 0.11, 0.15, p.hair, 0, -0.135, 0.20),
		ellipNode("earL", 0.07, 1, 1, 1, 6, 4, p.skinDark, -0.25, -0.02, 0),
		ellipNode("earR", 0.07, 1, 1, 1, 6, 4, p.skinDark, 0.25, -0.02, 0),
		// 帽子：帽顶 + 前檐 + 白徽
		ellipNode("hatTop", 0.275, 1.0, 0.62, 1.0, 12, 8, p.shirt, 0, 0.175, 0),
		boxNode("hatBrim", 0.52, 0.09, 0.36, p.shirt, 0, 0.055, 0.16),
		ellipNode("hatBadge", 0.075, 1, 1, 0.5, 8, 6, p.glove, 0, 0.175, 0.235),
	)

	r.head = head
	r.root.Add(torso, head, r.hipL, r.hipR, r.armL, r.armR)
	return r
}

// buildGoomba 栗宝宝：棕色蘑菇头 + 怒眉 + 两只脚。
func buildGoomba(p *palette) *game.Node {
	root := game.NewNode("goomba")
	root.Add(
		ellipNode("body", 0.28, 1.06, 0.92, 1.0, 10, 6, p.gBody, 0, 0.30, 0),
		ellipNode("eyeWL", 0.085, 1, 1.15, 0.8, 8, 5, p.gFace, -0.10, 0.34, 0.21),
		ellipNode("eyeWR", 0.085, 1, 1.15, 0.8, 8, 5, p.gFace, 0.10, 0.34, 0.21),
		ellipNode("pupilL", 0.045, 1, 1, 1, 6, 4, p.gPupil, -0.10, 0.335, 0.262),
		ellipNode("pupilR", 0.045, 1, 1, 1, 6, 4, p.gPupil, 0.10, 0.335, 0.262),
		boxNode("browL", 0.17, 0.055, 0.07, p.gPupil, -0.10, 0.45, 0.215),
		boxNode("browR", 0.17, 0.055, 0.07, p.gPupil, 0.10, 0.45, 0.215),
		boxNode("footL", 0.19, 0.13, 0.27, p.gFoot, -0.15, 0.065, 0.02),
		boxNode("footR", 0.19, 0.13, 0.27, p.gFoot, 0.15, 0.065, 0.02),
	)
	root.Find("browL").Rot.Z = -0.5
	root.Find("browR").Rot.Z = 0.5
	return root
}

// buildKoopa 乌龟：绿龟壳 + 黄肚甲 + 投头。
func buildKoopa(p *palette, red bool) *game.Node {
	root := game.NewNode("koopa")
	shellMat := p.kShell
	if red {
		shellMat = matOf(game.RGB(206, 62, 52), game.ShadePhong)
	}
	root.Add(
		ellipNode("shell", 0.30, 1.0, 0.90, 0.98, 10, 7, shellMat, 0, 0.34, -0.03),
		boxNode("belly", 0.36, 0.30, 0.24, p.kBelly, 0, 0.30, 0.20),
		ellipNode("head", 0.16, 1.0, 0.95, 1.05, 10, 6, p.kHead, 0, 0.58, 0.20),
		ellipNode("eyeWL", 0.055, 1, 1.1, 0.8, 6, 4, p.gFace, -0.065, 0.62, 0.30),
		ellipNode("eyeWR", 0.055, 1, 1.1, 0.8, 6, 4, p.gFace, 0.065, 0.62, 0.30),
		ellipNode("pupilL", 0.03, 1, 1, 1, 6, 4, p.gPupil, -0.065, 0.62, 0.335),
		ellipNode("pupilR", 0.03, 1, 1, 1, 6, 4, p.gPupil, 0.065, 0.62, 0.335),
		boxNode("footL", 0.15, 0.12, 0.24, p.kFoot, -0.14, 0.06, 0.02),
		boxNode("footR", 0.15, 0.12, 0.24, p.kFoot, 0.14, 0.06, 0.02),
	)
	return root
}

// buildCoin 金币：外层节点管自转，内层圆盘轴朝 Z（面向相机）。
func buildCoin(p *palette) *game.Node {
	outer := game.NewNode("coin")
	disc := game.NewMeshNode("disc", game.NewCylinder(0.24, 0.11, 16), p.coin)
	disc.Rot.X = game.Radians(90)
	outer.Add(disc)
	return outer
}

// buildMushroom 超级蘑菇。
func buildMushroom(p *palette) *game.Node {
	root := game.NewNode("mushroom")
	root.Add(
		ellipNode("cap", 0.24, 1.0, 0.78, 1.0, 10, 7, p.shirt, 0, 0.30, 0),
		boxNode("stem", 0.22, 0.24, 0.22, p.glove, 0, 0.12, 0),
		ellipNode("spot1", 0.07, 1, 1, 0.6, 6, 4, p.glove, 0, 0.44, 0.04),
		ellipNode("spot2", 0.06, 1, 1, 0.6, 6, 4, p.glove, -0.15, 0.34, 0.10),
		ellipNode("spot3", 0.06, 1, 1, 0.6, 6, 4, p.glove, 0.15, 0.34, 0.10),
		ellipNode("eye1", 0.025, 1, 1.2, 0.8, 6, 4, p.pupil, -0.06, 0.17, 0.115),
		ellipNode("eye2", 0.025, 1, 1.2, 0.8, 6, 4, p.pupil, 0.06, 0.17, 0.115),
	)
	return root
}

// buildCloud 云：几团球拼成。
func buildCloud(p *palette) *game.Node {
	g := game.NewNode("cloud")
	g.Add(
		ellipNode("a", 0.95, 1, 0.85, 0.9, 10, 6, p.cloud, 0, 0, 0),
		ellipNode("b", 0.72, 1, 0.9, 0.9, 10, 6, p.cloud, 1.0, -0.12, 0.08),
		ellipNode("c", 0.66, 1, 0.9, 0.9, 10, 6, p.cloud, -1.05, -0.15, 0.08),
		ellipNode("d", 0.60, 1, 0.95, 0.9, 10, 6, p.cloud, 0.25, 0.42, 0),
	)
	return g
}

// buildBush 灌木丛。
func buildBush(p *palette) *game.Node {
	g := game.NewNode("bush")
	g.Add(
		ellipNode("a", 0.62, 1, 0.8, 1, 8, 6, p.bush, 0, 0.25, 0),
		ellipNode("b", 0.46, 1, 0.8, 1, 8, 6, p.bush, 0.72, 0.16, 0.05),
		ellipNode("c", 0.44, 1, 0.8, 1, 8, 6, p.bush, -0.68, 0.14, 0.05),
	)
	return g
}

// buildHill 远山：压扁的半球。
func buildHill(p *palette, radius, height float32) *game.Node {
	g := game.NewNode("hill")
	g.Add(ellipNode("h", radius, 1, height/(2*radius), 0.6, 14, 8, p.hill, 0, height/2-2.6, 0))
	return g
}

// buildCastle 通关城堡。
func buildCastle(p *palette) *game.Node {
	g := game.NewNode("castle")
	g.Add(
		boxNode("wall", 5.2, 3.4, 1.6, p.castle, 0, 1.7, 0),
		boxNode("towerL", 1.5, 5.0, 1.5, p.castle, -2.1, 2.5, 0),
		boxNode("towerR", 1.5, 5.0, 1.5, p.castle, 2.1, 2.5, 0),
		boxNode("door", 1.3, 1.9, 0.35, p.castleRoof, 0, 0.95, 0.72),
		boxNode("roofL", 1.9, 0.5, 1.9, p.castleRoof, -2.1, 5.2, 0),
		boxNode("roofR", 1.9, 0.5, 1.9, p.castleRoof, 2.1, 5.2, 0),
		boxNode("roofM", 5.6, 0.45, 1.9, p.castleRoof, 0, 3.6, 0),
		boxNode("crenL", 1.5, 0.35, 1.5, p.castle, -2.1, 5.6, 0),
		boxNode("crenR", 1.5, 0.35, 1.5, p.castle, 2.1, 5.6, 0),
		boxNode("flag", 0.12, 2.0, 0.12, p.pole, 0, 6.5, 0),
		boxNode("flag1", 1.1, 0.65, 0.06, p.flag, 0.6, 7.2, 0),
	)
	return g
}
