package main

import "github.com/2252688138/Guis/game"

// c8 把浮点颜色钳到 0~255。
func c8(v float32) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func col(r, g, b float32) game.RGBA { return game.RGB(c8(r), c8(g), c8(b)) }

// noise2 确定性伪随机（0~1），纹理里加斑驳用。
func noise2(x, y int) float32 {
	n := x*374761393 + y*668265263
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	if n < 0 {
		n = -n
	}
	return float32(n%1000) / 1000
}

// texBrick 经典砖块：4 层错缝，带勾缝与明暗噪点。
func texBrick() *game.Texture {
	const n = 32
	t := game.NewTexture(n, n)
	for y := 0; y < n; y++ {
		row := y / 8
		off := 0
		if row%2 == 1 {
			off = 8
		}
		for x := 0; x < n; x++ {
			mortar := y%8 >= 6 || (x+off)%16 >= 14
			if mortar {
				t.Set(x, y, col(92, 44, 20))
				continue
			}
			base := 200 - float32(y%8)*7 + (noise2(x, y)-0.5)*24
			t.Set(x, y, col(base, base*0.42, base*0.17))
		}
	}
	return t
}

// glyphQ 问号块上的 8×8 问号点阵。
var glyphQ = [8]string{
	"  ####  ",
	" ##  ## ",
	" ##  ## ",
	"    ##  ",
	"   ##   ",
	"   ##   ",
	"        ",
	"   ##   ",
}

// texQuestion 问号块：金块 + 中央问号 + 四角铆钉。
func texQuestion() *game.Texture {
	const n = 32
	t := game.NewTexture(n, n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			edge := x < 3 || y < 3 || x > n-4 || y > n-4
			if edge {
				t.Set(x, y, col(96, 58, 14))
				continue
			}
			light := float32(n-x+y) / float32(2*n)
			v := 198 + light*46 + (noise2(x, y)-0.5)*10
			t.Set(x, y, col(v, v*0.70, v*0.17))
		}
	}
	// 中央问号（8×8 点阵 ×2 = 16×16）
	for gy := 0; gy < 8; gy++ {
		for gx := 0; gx < 8; gx++ {
			if glyphQ[gy][gx] != '#' {
				continue
			}
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					t.Set(12+gx*2+dx, 8+gy*2+dy, col(255, 250, 232))
				}
			}
		}
	}
	// 四角铆钉
	for _, c := range [][2]int{{5, 5}, {n - 6, 5}, {5, n - 6}, {n - 6, n - 6}} {
		t.Set(c[0], c[1], col(255, 226, 150))
		t.Set(c[0]+1, c[1], col(180, 120, 40))
		t.Set(c[0], c[1]+1, col(180, 120, 40))
	}
	return t
}

// texStone 硬石块：灰色斑驳 + 石缝。
func texStone() *game.Texture {
	const n = 32
	t := game.NewTexture(n, n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			seam := x%16 == 0 || y%16 == 0
			v := 150 + (noise2(x/2, y/2)-0.5)*40
			if seam {
				v = 96
			}
			t.Set(x, y, col(v, v*1.02, v*1.08))
		}
	}
	return t
}

// texGrass 草皮：上层嫩绿，下层深绿，横向细纹。
func texGrass() *game.Texture {
	const n = 32
	t := game.NewTexture(n, n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			v := 1 - float32(y)/float32(n)*0.55
			j := (noise2(x, y)-0.5)*22
			t.Set(x, y, col(52*v+18+j, 158*v+34+j, 62*v+16+j))
		}
	}
	// 顶部亮草尖
	for x := 0; x < n; x++ {
		if x%3 == 0 {
			t.Set(x, 0, col(150, 224, 110))
			t.Set(x, 1, col(120, 205, 92))
		}
	}
	return t
}

// texDirt 泥土：棕色 + 小石子。
func texDirt() *game.Texture {
	const n = 32
	t := game.NewTexture(n, n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			j := (noise2(x, y) - 0.5) * 34
			if noise2(x/3+7, y/3+3) > 0.82 {
				j += 34
			}
			t.Set(x, y, col(132+j, 86+j*0.7, 44+j*0.4))
		}
	}
	return t
}

// texPipe 管道：竖向高光 + 深色边。
func texPipe() *game.Texture {
	const n = 32
	t := game.NewTexture(n, n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			u := float32(x) / float32(n)
			// 中间偏左一条高光
			sh := float32(1)
			switch {
			case u < 0.10 || u > 0.90:
				sh = 0.55
			case u < 0.30:
				sh = 0.85
			case u < 0.48:
				sh = 1.25
			case u < 0.60:
				sh = 1.0
			default:
				sh = 0.75
			}
			j := (noise2(x, y) - 0.5) * 10
			t.Set(x, y, col(46*sh+j, 168*sh+j, 60*sh+j))
		}
	}
	return t
}

// texCoinIcon HUD 用的小金币图标。
func texCoinIcon() *game.Texture {
	const n = 16
	t := game.NewTexture(n, n)
	cx, cy, r := 7.5, 7.5, 7.0
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			d := dx*dx + dy*dy
			if d > r*r {
				t.Set(x, y, game.RGBA{})
				continue
			}
			sh := float32(1 - d/(r*r)*0.5)
			t.Set(x, y, col(255*sh, 206*sh, 64*sh))
		}
	}
	return t
}
