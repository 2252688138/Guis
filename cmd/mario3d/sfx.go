package main

import "github.com/2252688138/Guis/game"

// sfxBank 程序合成的 8-bit 音效（不依赖外部音频文件）。
type sfxBank struct {
	player                                           game.Player
	muted                                            bool
	jump, coin, stomp, bump, power, die, win, kick *game.Sound
}

func newSFXBank() *sfxBank {
	b := &sfxBank{}
	func() {
		defer func() { _ = recover() }()
		b.player = game.OpenPlayer()
	}()
	if b.player == nil {
		return b
	}
	b.jump = notes([]float32{480, 660, 880}, 0.045)
	b.coin = notes([]float32{1047, 1319}, 0.06)
	b.stomp = notes([]float32{300, 200}, 0.05)
	b.bump = notes([]float32{170}, 0.07)
	b.kick = notes([]float32{392, 523}, 0.05)
	b.power = notes([]float32{523, 659, 784, 1047, 1319}, 0.06)
	b.die = notes([]float32{784, 659, 523, 392, 262}, 0.11)
	b.win = notes([]float32{523, 659, 784, 1047, 784, 1047, 1319}, 0.13)
	return b
}

// notes 把一串音高拼成一个短音效。
func notes(freqs []float32, dur float32) *game.Sound {
	s := &game.Sound{SampleRate: 44100, Channels: 1}
	for _, f := range freqs {
		t := game.Tone(f, dur, 44100)
		if t == nil || len(t.Data) == 0 {
			continue
		}
		if t.Channels > 0 {
			s.Channels = t.Channels
		}
		s.Data = append(s.Data, t.Data...)
	}
	return s
}

func (b *sfxBank) play(s *game.Sound, vol float32) {
	if b == nil || b.player == nil || b.muted || s == nil || len(s.Data) == 0 {
		return
	}
	b.player.Play(s, game.PlayOpt{Volume: vol})
}

// toggleMute 静音开关（M 键）。返回当前是否静音。
func (b *sfxBank) toggleMute() bool {
	if b == nil {
		return false
	}
	b.muted = !b.muted
	return b.muted
}
