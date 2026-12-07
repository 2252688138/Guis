package main

// Pt 形状内格子的坐标：4×4 网格中的列 C / 行 R（都从 0 开始，R 向下）。
type Pt struct{ C, R int }

// shapeDef 一种方块的四个旋转态与配色。
type shapeDef struct {
	name  string
	color uint32
	rots  [4][]Pt
}

// shapes 七种标准俄罗斯方块（顺序即棋盘上的颜色索引 +1）。
var shapes [7]shapeDef

func init() {
	base := [7][]Pt{
		{{1, 0}, {1, 1}, {1, 2}, {1, 3}}, // I
		{{0, 1}, {0, 2}, {1, 1}, {1, 2}}, // O
		{{0, 1}, {1, 0}, {1, 1}, {1, 2}}, // T
		{{0, 1}, {0, 2}, {1, 0}, {1, 1}}, // S
		{{0, 0}, {0, 1}, {1, 1}, {1, 2}}, // Z
		{{0, 0}, {1, 0}, {1, 1}, {1, 2}}, // J
		{{0, 2}, {1, 0}, {1, 1}, {1, 2}}, // L
	}
	names := [7]string{"I", "O", "T", "S", "Z", "J", "L"}
	colors := [7]uint32{0x22D3EE, 0xFACC15, 0xA855F7, 0x4ADE80, 0xF87171, 0x60A5FA, 0xFB923C}
	for i := range shapes {
		shapes[i].name = names[i]
		shapes[i].color = colors[i]
		cur := base[i]
		for r := 0; r < 4; r++ {
			shapes[i].rots[r] = cur
			if i == 1 { // O 块旋转后位置不变，避免视觉跳动
				cur = base[i]
				continue
			}
			cur = rotCW(cur)
		}
	}
}

// rotCW 4×4 网格内顺时针旋转 90°。
func rotCW(ps []Pt) []Pt {
	out := make([]Pt, len(ps))
	for i, p := range ps {
		out[i] = Pt{C: 3 - p.R, R: p.C}
	}
	return out
}

// bounds 返回形状在 4×4 网格中的紧凑包围盒（含），用于预览裁剪。
func bounds(ps []Pt) (minC, maxC, minR, maxR int) {
	minC, minR = 4, 4
	for _, p := range ps {
		if p.C < minC {
			minC = p.C
		}
		if p.C > maxC {
			maxC = p.C
		}
		if p.R < minR {
			minR = p.R
		}
		if p.R > maxR {
			maxR = p.R
		}
	}
	return
}
