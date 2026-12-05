// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 配色令牌与颜色工具：组件库只认字符串色值（"#RRGGBB" / "rgba(r,g,b,a)"），
// 直接交给 ui.Surface 绘制，不需要任何 GPU 资源。

import (
	"fmt"
	"strconv"
	"strings"
)

// Palette 组件库的语义色令牌，与 GPU 版 ui 控件的主题 token 一一对应。
type Palette struct {
	// BG 窗口底色。
	BG string
	// Panel 侧栏 / 工具条底色。
	Panel string
	// Card 卡片、输入框、表头底色。
	Card string
	// Border 分隔线与描边色。
	Border string
	// Ink 主文字色。
	Ink string
	// InkSub 次级文字色。
	InkSub string
	// Muted 弱化文字色（占位符、坐标轴标签）。
	Muted string
	// Accent 主强调色（主按钮、滑块、选中态）。
	Accent string
	// Accent2 次强调色（装饰渐变、第二组数据）。
	Accent2 string
	// OK 成功色。
	OK string
	// Warn 警告色。
	Warn string
	// Danger 危险色。
	Danger string
	// Selection 选中背景（半透明）。
	Selection string
	// Shadow 阴影色（半透明）。
	Shadow string
}

// Dark 深色配色（默认）。
func Dark() Palette {
	return Palette{
		BG: "#0a0f1c", Panel: "#111a2b", Card: "#17203a", Border: "#243352",
		Ink: "#e9eefb", InkSub: "#a8b6d2", Muted: "#6d7d9c",
		Accent: "#4c8dff", Accent2: "#a855f7", OK: "#28c76f",
		Warn: "#ffab2e", Danger: "#ff5f5f",
		Selection: rgba("#4c8dff", 0.16), Shadow: "rgba(0,0,0,0.35)",
	}
}

// Light 浅色配色。
func Light() Palette {
	return Palette{
		BG: "#eef2fa", Panel: "#ffffff", Card: "#f5f8ff", Border: "#d8e2f3",
		Ink: "#152238", InkSub: "#4b5c78", Muted: "#8794ad",
		Accent: "#2f6fed", Accent2: "#8b5cf6", OK: "#12b76a",
		Warn: "#f79009", Danger: "#ef4444",
		Selection: rgba("#2f6fed", 0.10), Shadow: "rgba(16,32,64,0.16)",
	}
}

// Fade 把颜色按 alpha 淡化（hover 底色、轨道底色等）。
func (p Palette) Fade(c string, alpha float32) string { return rgba(c, alpha) }

// rgba 输出带 alpha 的 "rgba(r,g,b,a)" 字面量。
func rgba(c string, alpha float32) string {
	r, g, b := rgbOf(c)
	return fmt.Sprintf("rgba(%d,%d,%d,%.3f)", r, g, b, clamp01(alpha))
}

// mix 线性混合两种颜色（t=0 取 a，t=1 取 b）。
func mix(a, b string, t float32) string {
	t = clamp01(t)
	ar, ag, ab := rgbOf(a)
	br, bg, bb := rgbOf(b)
	lerp := func(x, y int) int { return int(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return fmt.Sprintf("rgb(%d,%d,%d)", lerp(ar, br), lerp(ag, bg), lerp(ab, bb))
}

// rgbOf 解析 "#rgb" / "#rrggbb" / "rgb(r,g,b)" / "rgba(r,g,b,a)"，失败返回白色。
func rgbOf(c string) (int, int, int) {
	c = strings.TrimSpace(c)
	if strings.HasPrefix(c, "#") {
		h := strings.TrimPrefix(c, "#")
		if len(h) == 3 {
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		}
		if len(h) >= 6 {
			r, err1 := strconv.ParseUint(h[0:2], 16, 8)
			g, err2 := strconv.ParseUint(h[2:4], 16, 8)
			b, err3 := strconv.ParseUint(h[4:6], 16, 8)
			if err1 == nil && err2 == nil && err3 == nil {
				return int(r), int(g), int(b)
			}
		}
		return 255, 255, 255
	}
	if strings.HasPrefix(c, "rgb") {
		body := c[strings.IndexByte(c, '(')+1:]
		body = strings.TrimSuffix(body, ")")
		parts := strings.Split(body, ",")
		var out [3]int
		for i := 0; i < 3 && i < len(parts); i++ {
			f, err := strconv.ParseFloat(strings.TrimSpace(parts[i]), 64)
			if err != nil {
				return 255, 255, 255
			}
			out[i] = int(f + 0.5)
		}
		return out[0], out[1], out[2]
	}
	return 255, 255, 255
}

// clamp01 把值夹到 [0,1]。
func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// clampF 把值夹到 [lo,hi]。
func clampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
