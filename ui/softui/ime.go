// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package softui

// 输入法接线：把「聚焦输入控件的光标矩形」交给宿主，宿主再转给平台层。
//
//	Windows：宿主实现 IMEHost → ui.App.SetTextInputRect → Window.SetIMECompRect
//	其他平台 / 没有宿主：用内嵌候选条（SetCandidates）在光标下方自绘，点选回调宿主。

import (
	"strconv"
	"strings"

	"github.com/2252688138/Guis/ui"
)

// IMEHost 平台输入法桥（宿主实现，通常是 ui.App 的适配器）。
type IMEHost interface {
	// SetTextInputRect 上报输入焦点矩形（逻辑像素，相对画布左上角）。
	SetTextInputRect(x, y, w, h float32)
}

// 候选条尺寸参数（逻辑像素）。
const (
	candRowH  = 26.0
	candPadX  = 10.0
	candGap   = 2.0
	candRad   = 6.0
	candMaxWn = 6
)

// SetIMEHost 绑定平台输入法桥（nil 表示解绑）。
func (c *Ctx) SetIMEHost(h IMEHost) { c.imeHost = h }

// SetTextInputRect 控件在聚焦态上报自己的光标矩形（逻辑像素）。
//
// 每帧上报一次：帧末统一回调宿主；本帧没有控件上报则视为失焦，不再回调。
func (c *Ctx) SetTextInputRect(r ui.RectF) {
	c.imeRect = r
	c.imeValid = true
}

// IMEAnchor 本帧上报的光标矩形（ok=false 表示本帧无聚焦输入控件）。
func (c *Ctx) IMEAnchor() (ui.RectF, bool) { return c.imeRect, c.imeValid }

// SetCandidates 设置输入法候选列表（空表示收起候选条）。
func (c *Ctx) SetCandidates(list []string) {
	if len(list) == 0 {
		c.cand = c.cand[:0]
		return
	}
	c.cand = append(c.cand[:0], list...)
}

// Candidates 当前候选列表。
func (c *Ctx) Candidates() []string { return c.cand }

// SetOnCandidatePick 候选项点选回调（参数为下标）。
func (c *Ctx) SetOnCandidatePick(fn func(i int)) { c.candPick = fn }

// flushIME 帧末把光标矩形回调给宿主；下一帧控件要重新上报。
func (c *Ctx) flushIME() {
	if c.imeHost != nil && c.imeValid {
		c.imeHost.SetTextInputRect(c.imeRect.X, c.imeRect.Y, c.imeRect.W, c.imeRect.H)
	}
	c.imeValid = false
}

// candidateID 候选条命中区 ID。
func candidateID(i int) string { return "cand:" + strconv.Itoa(i) }

// handleCandidateClick 候选条点击（BeginFrame 里在控件命中之先结算）。
func (c *Ctx) handleCandidateClick() bool {
	if !strings.HasPrefix(c.click, "cand:") {
		return false
	}
	idx, err := strconv.Atoi(strings.TrimPrefix(c.click, "cand:"))
	c.click = ""
	c.hasPl = false
	if err == nil && idx >= 0 && idx < len(c.cand) && c.candPick != nil {
		c.candPick(idx)
	}
	return true
}

// drawCandidates 在光标下方画内嵌候选条（没有平台 IME 时兜底）。
//
// 命中区登记进本帧栈，下一帧点击才会命中（与其它控件一致）。
func (c *Ctx) drawCandidates() {
	if len(c.cand) == 0 || !c.imeValid || c.S == nil {
		return
	}
	p := c.Pal
	x, y := c.imeRect.X, c.imeRect.Y+c.imeRect.H+4
	n := len(c.cand)
	if n > candMaxWn {
		n = candMaxWn
	}
	// 尺寸：等宽按最长候选估算，避免每项宽度跳动。
	wItem := c.imeRect.W / float32(n)
	if wItem < 44 {
		wItem = 44
	}
	barW := wItem*float32(n) + candPadX*2
	if barW > 420 {
		barW = 420
		wItem = (barW - candPadX*2) / float32(n)
	}
	bar := ui.Rect(x, y, barW, candRowH)
		c.S.Shadow(bar, candRad, 10, 0, 2, p.Shadow)
	c.S.FillRoundRect(bar, candRad, p.Card)
	c.S.StrokeRoundRect(bar, candRad, 1, p.Border)
	for i := 0; i < n; i++ {
		r := ui.Rect(bar.X+candPadX+float32(i)*wItem, bar.Y, wItem-candGap, bar.H)
		hot := c.inside && insideRect(r, c.mx, c.my)
		if hot {
						c.S.FillRoundRect(ui.Rect(r.X, r.Y+2, r.W, r.H-4), 4, p.Selection)
		}
		c.TextMid(r, c.cand[i], fsSmall, wtMedium, p.Ink)
		// 命中区按「帧末登记」：
		c.hits = append(c.hits, hitArea{r: r, id: candidateID(i)})
		c.a11y(candidateID(i), ui.A11yMenuItem, c.cand[i], "")
	}
}
