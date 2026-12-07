package main

import (
	"fmt"
	"image"
	"math"

	"github.com/2252688138/Guis/game"
)

type hudTex struct {
	tex  *game.Texture
	w, h float32
}

// hudText 把字符串烘焙成纹理并缓存（分数变了才重建）。
type hudText struct {
	font  *game.BitmapFont
	cache map[string]*hudTex
	coin  *game.Texture
}

func newHUDText() *hudText {
	return &hudText{font: game.BuiltinFont(), cache: map[string]*hudTex{}}
}

func (h *hudText) tex(s string, c game.RGBA) (*game.Texture, float32, float32) {
	key := fmt.Sprintf("%s|%d,%d,%d", s, c.R, c.G, c.B)
	if t, ok := h.cache[key]; ok {
		return t.tex, t.w, t.h
	}
	const scale = 2.0
	w, hh := h.font.Measure(s, scale)
	W, H := int(w)+6, int(hh)+6
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	// 先画黑色阴影，再画本体
	h.font.DrawText(img, s, 3, 4, scale, game.RGB(20, 22, 34))
	h.font.DrawText(img, s, 2, 2, scale, c)
	t := game.TextureFromImage(img)
	h.cache[key] = &hudTex{tex: t, w: float32(W), h: float32(H)}
	return t, float32(W), float32(H)
}

func (g *gameWorld) putText(txt string, x, y, sc float32, c game.RGBA) float32 {
	tex, tw, th := g.hud.tex(txt, c)
	if tex == nil {
		return 0
	}
	g.batch.Add(game.Sprite{Pos: game.V2(x, y), Size: game.V2(tw*sc, th*sc), Texture: tex})
	return tw * sc
}

func (g *gameWorld) putTextCentered(txt string, cx, y, sc float32, c game.RGBA) {
	tex, tw, th := g.hud.tex(txt, c)
	if tex == nil {
		return
	}
	g.batch.Add(game.Sprite{
		Pos:     game.V2(cx-tw*sc/2, y),
		Size:    game.V2(tw*sc, th*sc),
		Texture: tex,
	})
}

// drawHUD 在 3D 帧上叠加 HUD（每帧在 Draw 里重建 SpriteBatch）。
func (g *gameWorld) drawHUD() {
	rv := g.eng.Renderer
	if rv == nil || g.hud == nil || g.batch == nil {
		return
	}
	w, h := rv.W, rv.H
	if w <= 0 || h <= 0 {
		return
	}
	fw := float32(w)
	fh := float32(h)
	s := fh / 450.0
	pad := 18 * s

	white := game.RGB(255, 255, 255)
	gold := game.RGB(255, 214, 88)
	cream := game.RGB(250, 246, 226)

	// 左上：分数
	g.putText("MARIO", pad, pad, s, white)
	g.putText(fmt.Sprintf("%06d", g.score), pad, pad+22*s, s, cream)

	// 金币
	icon := g.coinIcon()
	if icon != nil {
		cs := 20 * s
		g.batch.Add(game.Sprite{Pos: game.V2(pad, pad+48*s), Size: game.V2(cs, cs), Texture: icon})
		g.putText(fmt.Sprintf("x%02d", g.coinCount), pad+cs+6*s, pad+48*s+(cs-18*s)/2, s, cream)
	}

	// WORLD / TIME
	g.putText("WORLD", fw*0.40, pad, s, white)
	g.putText("1-1", fw*0.40, pad+22*s, s, cream)
	g.putText("TIME", fw*0.60, pad, s, white)
	g.putText(fmt.Sprintf("%03d", int(g.timeLeft)), fw*0.60, pad+22*s, s, cream)

	// 生命
	g.putText("LIVES", pad, fh-52*s, s, white)
	g.putText(fmt.Sprintf("x%d", g.lives), pad, fh-30*s, s, gold)

	// 右下角 FPS（性能观测）
	if fs := g.eng.FrameStats(); fs.Ms > 0 {
		g.putText(fmt.Sprintf("%.0f FPS", 1000/fs.Ms), fw-96*s, fh-26*s, s*0.85, game.RGB(226, 234, 244))
	}
	if g.muted {
		g.putText("MUTE (M)", fw-96*s, fh-48*s, s*0.8, game.RGB(255, 220, 140))
	}

	// 未取得焦点时的操作提示
	if g.eng.Input != nil && !g.tipsOff && g.tipT < 9 {
		g.tipT += 1.0 / 60.0
		g.putTextCentered("CLICK SCREEN,  A/D MOVE,  SHIFT RUN,  SPACE JUMP", fw/2, fh-26*s, s*0.7, game.RGB(240, 246, 252))
	}

	// 暂停 / 横幅
	if g.paused && g.state == stPlay {
		g.putTextCentered("PAUSED", fw/2, fh*0.42, s*1.8, gold)
		g.putTextCentered("PRESS P TO RESUME - R TO RESTART", fw/2, fh*0.55, s*0.85, cream)
	}
	if g.bannerT > 0 && g.banner != "" {
		g.putTextCentered(g.banner, fw/2, fh*0.34, s*2.0, gold)
	}
	if g.state == stWin && g.bannerT > 0 {
		g.putTextCentered(fmt.Sprintf("TIME BONUS %d", int(g.timeLeft)*10), fw/2, fh*0.34+34*s*2, s, cream)
	}

	// 世界坐标飘字
	cam := g.eng.Camera
	if cam != nil && len(g.pops) > 0 {
		projScale := fh / (2 * camZ * float32(math.Tan(float64(cam.FOVY)*math.Pi/360)))
		for _, pt := range g.pops {
			if pt.tex == nil {
				continue
			}
			sx := fw/2 + (pt.wx-g.camX)*projScale
			sy := fh/2 - (pt.wy-g.camY)*projScale
			g.batch.Add(game.Sprite{
				Pos:     game.V2(sx-pt.w*0.5*s, sy-pt.h*0.5*s),
				Size:    game.V2(pt.w*s, pt.h*s),
				Texture: pt.tex,
			})
		}
	}
}

func (g *gameWorld) coinIcon() *game.Texture {
	if g.hud == nil {
		return nil
	}
	if g.hud.coin != nil {
		return g.hud.coin
	}
	g.hud.coin = texCoinIcon()
	return g.hud.coin
}
