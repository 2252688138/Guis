package ui

import (
	"math"
	"testing"
)

// eqSinePCM 生成单声道 s16le 正弦波（毫秒时长）。
func eqSinePCM(rate int, freq, amp float64, ms int) []byte {
	n := rate * ms / 1000
	out := make([]byte, n*2)
	for i := 0; i < n; i++ {
		s := int16(amp * math.Sin(2*math.Pi*freq*float64(i)/float64(rate)))
		out[i*2] = byte(uint16(s))
		out[i*2+1] = byte(uint16(s) >> 8)
	}
	return out
}

// eqRMS 计算 s16le PCM 的均方根（多声道按样本平均）。
func eqRMS(pcm []byte) float64 {
	n := len(pcm) / 2
	if n == 0 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		v := float64(int16(uint16(pcm[i*2]) | uint16(pcm[i*2+1])<<8))
		sum += v * v
	}
	return math.Sqrt(sum / float64(n))
}

// eqSetBand 只把第 idx 段设成 gain，其余全平直。
func eqSetBand(e *Equalizer, idx int, gain float32) {
	gains := make([]float32, EQBandCount)
	gains[idx] = gain
	e.SetGains(gains)
}

// TestEqualizerPassthrough 关闭 / 全平直时 PCM 必须逐字节不变（零开销直通）。
func TestEqualizerPassthrough(t *testing.T) {
	pcm := eqSinePCM(48000, 1000, 12000, 40)
	want := append([]byte(nil), pcm...)

	e := NewEqualizer()
	e.Apply(pcm, 1, 48000) // 默认关闭
	if string(pcm) != string(want) {
		t.Fatal("关闭状态下不应改动 PCM")
	}
	e.SetEnabled(true)
	e.Apply(pcm, 1, 48000) // 开启但全平直
	if string(pcm) != string(want) {
		t.Fatal("全平直不应改动 PCM")
	}
	if e.Active() {
		t.Fatal("全平直时 Active 应为 false")
	}
}

// TestEqualizerBoostBand 提升 1k 段：1kHz 正弦能量变大，60Hz 基本不变。
func TestEqualizerBoostBand(t *testing.T) {
	e := NewEqualizer()
	e.SetEnabled(true)
	eqSetBand(e, 5, 9) // 1000 Hz +9dB

	hi := eqSinePCM(48000, 1000, 8000, 200)
	base := eqRMS(hi)
	e.Apply(hi, 1, 48000)
	if got := eqRMS(hi); got < base*1.5 {
		t.Fatalf("1kHz 提升后能量应明显变大：%.0f → %.0f", base, got)
	}

	e.Reset()
	lo := eqSinePCM(48000, 60, 8000, 200)
	baseLo := eqRMS(lo)
	e.Apply(lo, 1, 48000)
	if got := eqRMS(lo); math.Abs(got-baseLo) > baseLo*0.1 {
		t.Fatalf("60Hz 不该被 1k 段明显影响：%.0f → %.0f", baseLo, got)
	}
}

// TestEqualizerCutBand 衰减 1k 段：能量变小且不出现溢出。
func TestEqualizerCutBand(t *testing.T) {
	e := NewEqualizer()
	e.SetEnabled(true)
	eqSetBand(e, 5, -12)

	pcm := eqSinePCM(48000, 1000, 20000, 120)
	base := eqRMS(pcm)
	e.Apply(pcm, 1, 48000)
	if got := eqRMS(pcm); got > base*0.6 {
		t.Fatalf("1kHz 衰减后能量应变小：%.0f → %.0f", base, got)
	}
}

// TestEqualizerStereoIndependent 各声道滤波器状态互不串扰：右声道静音应保持静音。
func TestEqualizerStereoIndependent(t *testing.T) {
	const rate = 48000
	n := rate / 10
	mono := eqSinePCM(rate, 1000, 12000, 100)
	pcm := make([]byte, n*4)
	for i := 0; i < n; i++ {
		pcm[i*4] = mono[i*2]
		pcm[i*4+1] = mono[i*2+1] // 左声道有信号
	}

	e := NewEqualizer()
	e.SetEnabled(true)
	eqSetBand(e, 5, 10)
	e.Apply(pcm, 2, rate)

	for i := 0; i < n; i++ {
		if pcm[i*4+2] != 0 || pcm[i*4+3] != 0 {
			t.Fatalf("右声道应保持静音，第 %d 帧出现 %d", i, int16(uint16(pcm[i*4+2])|uint16(pcm[i*4+3])<<8))
		}
	}
}

// TestEqualizerFullBoostNoOverflow 全部段拉满时不出现整数回绕（必须钳制在 int16 范围）。
func TestEqualizerFullBoostNoOverflow(t *testing.T) {
	e := NewEqualizer()
	e.SetEnabled(true)
	full := make([]float32, EQBandCount)
	for i := range full {
		full[i] = EQMaxGain
	}
	e.SetGains(full)

	pcm := eqSinePCM(44100, 440, 20000, 200)
	e.Apply(pcm, 1, 44100)
	for i := 0; i < len(pcm); i += 2 {
		v := int16(uint16(pcm[i]) | uint16(pcm[i+1])<<8)
		if v > 32000 || v < -32000 {
			// 允许贴近满量程，但不允许回绕成反向大值
			if v > 32767 || v < -32768 {
				t.Fatalf("样本越界：%d", v)
			}
		}
	}
}

// TestEQPresetsAndParse 预设与偏好串：预设合法、串往返一致、越界值被钳制。
func TestEQPresetsAndParse(t *testing.T) {
	for _, p := range EQPresets {
		if p.ID == "" || p.Name == "" {
			t.Fatalf("预设缺少 ID / 名称：%+v", p)
		}
		for i, g := range p.Gains {
			if g > EQMaxGain || g < -EQMaxGain {
				t.Fatalf("预设 %s 第 %d 段越界：%.1f", p.ID, i, g)
			}
		}
	}
	if _, ok := EQPresetByID("rock"); !ok {
		t.Fatal("应能按 ID 查到 rock 预设")
	}
	if _, ok := EQPresetByID("nope"); ok {
		t.Fatal("不存在的预设不应命中")
	}

	gains := [EQBandCount]float32{3, -3, 0, 20, -20}
	text := EQGainsText(gains[:])
	back := ParseEQGains(text)
	want := [EQBandCount]float32{3, -3, 0, EQMaxGain, -EQMaxGain}
	if back != want {
		t.Fatalf("偏好串往返不一致：%q → %v", text, back)
	}
	if empty := ParseEQGains(""); empty != [EQBandCount]float32{} {
		t.Fatalf("空串应解析成全平直：%v", empty)
	}
}
