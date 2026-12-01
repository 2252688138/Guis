// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"math"
	"strconv"
	"strings"
	"sync"
)

// 10 段图形均衡器：每段一个峰值滤波器（RBJ biquad, peaking EQ），
// 串联在解码出的 s16le PCM 与音频设备之间（接入点见 music.go 的 runAudio）。
//
// 典型用法：
//
//	src, _ := ui.OpenMusic("song.mp3")
//	src.SetEQPreset("rock") // 或 src.SetEQGains([]float32{6, 4, 1, ...})
//	src.SetEQEnabled(true)
//	src.Play()
//
// 说明：滤波器只在增益非零时真正参与运算（全平直时零开销直通）；
// 切歌 / 定位后由 MusicSource 调 Reset 清空滤波器历史，避免残留失真。

// EQBandCount 均衡器段数。
const EQBandCount = 10

// EQMaxGain 单段增益上下限（dB）。
const EQMaxGain = 12

// EQPresetCustom 手动拖动滑块后的预设标识。
const EQPresetCustom = "custom"

// EQFreqs 各段中心频率（Hz）。
var EQFreqs = [EQBandCount]float32{31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}

// EQBandNames 各段的显示名（面板刻度用）。
var EQBandNames = [EQBandCount]string{"31", "62", "125", "250", "500", "1k", "2k", "4k", "8k", "16k"}

// EQPreset 一套内置均衡预设。
type EQPreset struct {
	ID    string
	Name  string
	Gains [EQBandCount]float32
}

// EQPresets 内置预设（顺序即面板展示顺序）。
var EQPresets = []EQPreset{
	{ID: "flat", Name: "平直", Gains: [EQBandCount]float32{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
	{ID: "pop", Name: "流行", Gains: [EQBandCount]float32{-1, 0.5, 1.5, 2, 1.5, 0, -0.5, 0.5, 1.5, 2}},
	{ID: "rock", Name: "摇滚", Gains: [EQBandCount]float32{4, 3, 1.5, -1, -1.5, 0.5, 2.5, 3.5, 4, 4}},
	{ID: "jazz", Name: "爵士", Gains: [EQBandCount]float32{3, 2, 1, 0.5, 0, -0.5, 1, 1.5, 2.5, 3}},
	{ID: "classical", Name: "古典", Gains: [EQBandCount]float32{3, 2.5, 2, 1.5, 0, -0.5, 0, 1.5, 2.5, 3.5}},
	{ID: "vocal", Name: "人声", Gains: [EQBandCount]float32{-2, -1, 0, 1.5, 3.5, 3, 1.5, 0, -1, -2}},
	{ID: "bass", Name: "低音", Gains: [EQBandCount]float32{6, 5, 4, 2, 0, 0, -1, -2, -3, -4}},
	{ID: "electronic", Name: "电子", Gains: [EQBandCount]float32{5, 4, 1, -1, 0, 1.5, 1.5, 2, 4, 4.5}},
}

// EQPresetByID 按 ID 查内置预设。
func EQPresetByID(id string) (EQPreset, bool) {
	for _, p := range EQPresets {
		if p.ID == id {
			return p, true
		}
	}
	return EQPreset{}, false
}

// EQGainsText 把 10 段增益序列化成偏好串（"3,2,1,..."，保留一位小数）。
func EQGainsText(gains []float32) string {
	parts := make([]string, 0, EQBandCount)
	for i := 0; i < EQBandCount; i++ {
		v := float32(0)
		if i < len(gains) {
			v = clampEQGain(gains[i])
		}
		parts = append(parts, strconv.FormatFloat(float64(v), 'f', 1, 32))
	}
	return strings.Join(parts, ",")
}

// ParseEQGains 解析偏好串；缺项补 0、越界截断（容错，不返回错误）。
func ParseEQGains(s string) [EQBandCount]float32 {
	var gains [EQBandCount]float32
	if strings.TrimSpace(s) == "" {
		return gains
	}
	for i, part := range strings.Split(s, ",") {
		if i >= EQBandCount {
			break
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(part), 32)
		if err != nil {
			continue
		}
		gains[i] = clampEQGain(float32(v))
	}
	return gains
}

// clampEQGain 把增益限制在 ±EQMaxGain。
func clampEQGain(v float32) float32 {
	if v > EQMaxGain {
		return EQMaxGain
	}
	if v < -EQMaxGain {
		return -EQMaxGain
	}
	return v
}

// eqBiquad 单个二阶节的直接 I 型实现（系数已按 a0 归一）。
type eqBiquad struct {
	b0, b1, b2 float64
	a1, a2     float64
	x1, x2     float64
	y1, y2     float64
}

// peaking 按 RBJ Audio EQ Cookbook 配置成峰值滤波器。
func (b *eqBiquad) peaking(rate, freq, gainDB, q float64) {
	if rate <= 0 || freq <= 0 {
		b.b0, b.b1, b.b2, b.a1, b.a2 = 1, 0, 0, 0, 0
		return
	}
	nyq := rate / 2
	if freq > nyq*0.48 {
		freq = nyq * 0.48
	}
	a := 1.0
	if gainDB != 0 {
		a = math.Pow(10, gainDB/40)
	}
	w0 := 2 * math.Pi * freq / rate
	cosw := math.Cos(w0)
	alpha := math.Sin(w0) / (2 * q)
	a0 := 1 + alpha/a
	b.b0 = (1 + alpha*a) / a0
	b.b1 = (-2 * cosw) / a0
	b.b2 = (1 - alpha*a) / a0
	b.a1 = (-2 * cosw) / a0
	b.a2 = (1 - alpha/a) / a0
}

// run 过一个样本并推进历史。
func (b *eqBiquad) run(x float64) float64 {
	y := b.b0*x + b.b1*b.x1 + b.b2*b.x2 - b.a1*b.y1 - b.a2*b.y2
	b.x2, b.x1 = b.x1, x
	b.y2, b.y1 = b.y1, y
	return y
}

// reset 清空历史（切歌 / 定位后调用）。
func (b *eqBiquad) reset() {
	b.x1, b.x2, b.y1, b.y2 = 0, 0, 0, 0
}

// Equalizer 10 段图形均衡器，可安全地被 UI 线程与解码线程并发使用。
type Equalizer struct {
	mu     sync.Mutex
	on     bool
	gains  [EQBandCount]float32
	preset string

	rate, ch int
	filters  [EQBandCount][]eqBiquad // 每段每声道一个节
}

// NewEqualizer 新建均衡器（默认关闭、全平直）。
func NewEqualizer() *Equalizer {
	return &Equalizer{preset: "flat"}
}

// SetEnabled 开关均衡器。
func (e *Equalizer) SetEnabled(on bool) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.on = on
	e.mu.Unlock()
}

// Enabled 是否开启。
func (e *Equalizer) Enabled() bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.on
}

// SetGains 设置 10 段增益（dB，±EQMaxGain），预设标记变为自定义。
func (e *Equalizer) SetGains(gains []float32) {
	if e == nil {
		return
	}
	e.mu.Lock()
	for i := 0; i < EQBandCount; i++ {
		v := float32(0)
		if i < len(gains) {
			v = clampEQGain(gains[i])
		}
		e.gains[i] = v
	}
	e.preset = EQPresetCustom
	e.rebuildLocked()
	e.mu.Unlock()
}

// Gains 返回当前增益副本。
func (e *Equalizer) Gains() []float32 {
	if e == nil {
		return make([]float32, EQBandCount)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]float32, EQBandCount)
	copy(out, e.gains[:])
	return out
}

// SetPreset 应用内置预设；id 不存在时忽略。
func (e *Equalizer) SetPreset(id string) {
	if e == nil {
		return
	}
	p, ok := EQPresetByID(id)
	if !ok {
		return
	}
	e.mu.Lock()
	e.gains = p.Gains
	e.preset = p.ID
	e.rebuildLocked()
	e.mu.Unlock()
}

// Preset 当前预设 ID（手动改过滑块则为 EQPresetCustom）。
func (e *Equalizer) Preset() string {
	if e == nil {
		return EQPresetCustom
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.preset
}

// Active 是否需要真正处理音频（开启且至少一段非零）。
func (e *Equalizer) Active() bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.activeLocked()
}

func (e *Equalizer) activeLocked() bool {
	if !e.on {
		return false
	}
	for i := 0; i < EQBandCount; i++ {
		if e.gains[i] != 0 {
			return true
		}
	}
	return false
}

// Reset 清空滤波器历史（切歌 / 定位后调用，避免上一段残留响一声）。
func (e *Equalizer) Reset() {
	if e == nil {
		return
	}
	e.mu.Lock()
	for i := range e.filters {
		for c := range e.filters[i] {
			e.filters[i][c].reset()
		}
	}
	e.mu.Unlock()
}

// Apply 就地把一段 s16le PCM 过一遍均衡器；未开启或全平直时原样返回。
func (e *Equalizer) Apply(pcm []byte, ch, rate int) {
	if e == nil || ch <= 0 || rate <= 0 {
		return
	}
	if len(pcm) < 2*ch {
		return
	}
	e.mu.Lock()
	if !e.activeLocked() {
		e.mu.Unlock()
		return
	}
	if e.rate != rate || e.ch != ch {
		e.rate, e.ch = rate, ch
		e.rebuildLocked()
	}
	filters := e.filters
	e.mu.Unlock()

	frameBytes := 2 * ch
	frames := len(pcm) / frameBytes
	for f := 0; f < frames; f++ {
		base := f * frameBytes
		for c := 0; c < ch; c++ {
			i := base + c*2
			x := float64(int16(uint16(pcm[i]) | uint16(pcm[i+1])<<8))
			for b := 0; b < EQBandCount; b++ {
				x = filters[b][c].run(x)
			}
			if x > 32767 {
				x = 32767
			} else if x < -32768 {
				x = -32768
			}
			v := uint16(int16(x))
			pcm[i] = byte(v)
			pcm[i+1] = byte(v >> 8)
		}
	}
}

// rebuildLocked 按当前采样率 / 声道数与增益重算全部系数（调用方持锁）。
func (e *Equalizer) rebuildLocked() {
	if e.rate <= 0 || e.ch <= 0 {
		return
	}
	// 图形均衡器 10 段按倍频程分布，Q 取 √2 让相邻段刚好交叠。
	const q = 1.41
	for b := 0; b < EQBandCount; b++ {
		if len(e.filters[b]) != e.ch {
			e.filters[b] = make([]eqBiquad, e.ch)
		}
		for c := 0; c < e.ch; c++ {
			e.filters[b][c].peaking(float64(e.rate), float64(EQFreqs[b]), float64(e.gains[b]), q)
		}
	}
}
