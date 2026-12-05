// guis — galleryCPU：媒体播放页（对标 cmd/gallery 的 media）
// 视频播放器 / 音频播放器 / 频谱 / 播放列表。
//
// CPU 版说明：真正的解码与逐帧上屏是 GPU 纹理管线的事，这里画出完整的播放器
// 界面骨架 —— 画面区域用渐变 + 时间推进的进度表示“正在播放”。

package main

import (
	"github.com/2252688138/Guis/ui"
	"github.com/2252688138/Guis/ui/softui"
)

// 媒体页状态。
var (
	mTab   int
	mPlay          = true
	mPos   float32 = 0.32
	mVol   float32 = 0.7
	mRate  int
	mLoop  bool
	mTrack int
)

// mTracks 播放列表。
var mTracks = []string{"夜曲 - Nocturne", "雨中漫步", "CPU 光栅圆舞曲", "像素与波形"}

// pageMedia 第 4 页：媒体播放。
func (a *app) pageMedia(p pal, c ui.RectF) {
	cx := a.softFrame(p)
	defer cx.EndFrame()
	g := a.newPG(p, c)
	g.head("媒体播放", "视频 / 音频 / 频谱 / 播放列表 —— CPU 版画出完整播放器界面，解码与纹理上屏由 GPU 管线负责")

	row := g.row(38)
	cx.Tabs("m.tabs", ui.Rect(row.X, row.Y, 240, 32), []string{"视频播放", "音频播放"}, &mTab)

	if mTab == 0 {
		// ---- 视频播放器 ----
		row = g.row(400)
		in := cx.Card(row, "视频播放器", "支持 mp4 / mkv / webm / m3u8（GPU 版）；此处演示控制条与画面比例")
		vw := minF(in.W, 720)
		vh := vw * 9 / 16
		if vh > 240 {
			vh = 240
			vw = vh * 16 / 9
		}
		vr := ui.Rect(in.X, in.Y, vw, vh)
		cx.S.FillRoundRectGrad(vr, 10, ui.LinearGradient(vr.X, vr.Y, vr.X+vr.W, vr.Y+vr.H,
			ui.Stop(0, "#101a30"), ui.Stop(1, "#1d2b4d")))
		// 画面里画点“内容”：随时间横向移动的亮块 + 中心播放标记
		if mPlay && a.playAnim {
			a.dirty = true
		}
		sp := animSin(a.t, 0.8)
		cx.S.FillCircle(vr.X+vr.W*(0.2+0.6*sp), vr.Y+vr.H*0.55, 26, fx(p.accent, 0.18))
		cx.S.FillCircle(vr.X+vr.W*(0.2+0.6*sp), vr.Y+vr.H*0.55, 10, fx(p.accent, 0.55))
		cx.TextMid(ui.Rect(vr.X, vr.Y, vr.W, vr.H), map[bool]string{true: "▸", false: "⏸"}[!mPlay], 34, 400, fx("#ffffff", 0.78))
		cx.TextIn(ui.Rect(vr.X+12, vr.Y+vr.H-26, vr.W-24, 18), "surface-demo.mp4　1920×1080　60fps", 10.5, 400, fx("#ffffff", 0.6), ui.SurfaceAlignLeft)

		// 控制条
		cy := vr.Y + vr.H + 14
		cx.Slider("m.pos", ui.Rect(in.X, cy, vw, 22), &mPos, 0, 1)
		byy := cy + 32
		if cx.Button("m.play", ui.Rect(in.X, byy, 84, 30), map[bool]string{true: "暂停", false: "播放"}[mPlay], softui.Primary) {
			mPlay = !mPlay
		}
		if cx.Button("m.stop", ui.Rect(in.X+94, byy, 72, 30), "停止", softui.Secondary) {
			mPlay, mPos = false, 0
		}
		cx.TextIn(ui.Rect(in.X+178, byy+6, 120, 18), "00:32 / 01:40", 11, 400, p.inkSub, ui.SurfaceAlignLeft)
		cx.TextIn(ui.Rect(in.X+310, byy+8, 34, 18), "倍速", 11, 400, p.muted, ui.SurfaceAlignLeft)
		cx.Segmented("m.rate", ui.Rect(in.X+350, byy, 150, 30), []string{"0.5×", "1×", "1.5×"}, &mRate)
		cx.SwitchRow("m.loop", "循环播放", "", ui.Rect(in.X+520, byy, 150, 30), &mLoop)
		cx.Slider("m.vol", ui.Rect(in.X+680, byy+4, minF(140, in.W-690), 22), &mVol, 0, 1)
		if mPlay {
			mPos += 0.0016
			if mPos > 1 {
				if mLoop {
					mPos = 0
				} else {
					mPos, mPlay = 1, false
				}
			}
		}
	} else {
		// ---- 音频播放器 ----
		cols := g.cols(2, 300)
		in := cx.Card(cols[0], "正在播放", "封面 / 频谱 / 控件")
		cover := ui.Rect(in.X, in.Y, 120, 120)
		cx.S.FillRoundRectGrad(cover, 12, ui.LinearGradient(cover.X, cover.Y, cover.X+cover.W, cover.Y+cover.H,
			ui.Stop(0, p.accent), ui.Stop(1, p.accent2)))
		cx.TextMid(cover, "◉", 36, 400, "#ffffff")
		cx.TextIn(ui.Rect(in.X+136, in.Y+10, in.W-140, 20), mTracks[mTrack], 14, 600, p.ink, ui.SurfaceAlignLeft)
		cx.TextIn(ui.Rect(in.X+136, in.Y+34, in.W-140, 18), "galleryCPU · Surface Sessions", 11, 400, p.muted, ui.SurfaceAlignLeft)
		a.waveChart(p, ui.Rect(in.X+136, in.Y+62, in.W-144, 58), a.series(40, a.t*2.4, 0.5, 0.4), p.accent2)
		cx.Slider("m.apos", ui.Rect(in.X, in.Y+132, in.W, 22), &mPos, 0, 1)
		cx.TextIn(ui.Rect(in.X, in.Y+158, in.W, 16), "01:12 / 03:48", 10.5, 400, p.muted, ui.SurfaceAlignCenter)
		if cx.Button("m.aprev", ui.Rect(in.X+in.W/2-84, in.Y+184, 52, 34), "⏮", softui.Secondary) {
			mTrack = (mTrack + len(mTracks) - 1) % len(mTracks)
		}
		if cx.Button("m.aplay", ui.Rect(in.X+in.W/2-24, in.Y+184, 56, 34), map[bool]string{true: "⏸", false: "▸"}[mPlay], softui.Primary) {
			mPlay = !mPlay
		}
		if cx.Button("m.anext", ui.Rect(in.X+in.W/2+40, in.Y+184, 52, 34), "⏭", softui.Secondary) {
			mTrack = (mTrack + 1) % len(mTracks)
		}
		cx.Slider("m.avol", ui.Rect(in.X, in.Y+232, in.W, 22), &mVol, 0, 1)

		in = cx.Card(cols[1], "播放列表", "点击切换曲目，当前曲目高亮")
		cx.List("m.list", ui.Rect(in.X, in.Y, in.W, 150), mTracks, &mTrack)
		cx.TextIn(ui.Rect(in.X, in.Y+164, in.W, 18), "共 4 首 · 总时长 14:22", 11, 400, p.muted, ui.SurfaceAlignLeft)
		cx.Alert("m.tip", ui.Rect(in.X, in.Y+192, in.W, 44), "CPU 版说明", "音频解码与播放需要外接后端；本页演示界面与控制逻辑。", softui.AlertInfo)
		if mPlay && a.playAnim {
			a.dirty = true
			mPos += 0.0016
			if mPos > 1 {
				mPos = 0
			}
		}
	}

	g.end()
}
