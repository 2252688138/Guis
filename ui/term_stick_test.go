// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

package ui

import (
	"testing"
	"time"
)

// TestTermInputSticksToBottom 回看历史时按任意键输入：视口回到最新输出。
//
// 回归：终端光标只在贴底（scrollOff == 0）时绘制，回看状态下输入命令，
// 回显落在底部而视口停在历史里，看起来就是「输入了内容，光标却不在最后一行」。
func TestTermInputSticksToBottom(t *testing.T) {
	st := NewTermState("t-term-stick")
	got := make(chan []byte, 4)
	st.OnData = func(p []byte) { got <- p }
	st.Resize(20, 6)
	for i := 0; i < 40; i++ {
		st.Feed([]byte("line\r\n"))
	}
	if st.ScrollOffsetLines() != 0 {
		t.Fatalf("正常输出后应贴底，实际 %d", st.ScrollOffsetLines())
	}
	st.ScrollLines(3)
	if st.ScrollOffsetLines() != 3 {
		t.Fatalf("回看后偏移应为 3，实际 %d", st.ScrollOffsetLines())
	}
	st.HandleChar('a')
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("OnData 未收到输入")
	}
	if st.ScrollOffsetLines() != 0 {
		t.Fatalf("输入后应贴底，实际偏移 %d", st.ScrollOffsetLines())
	}
}

// TestTermReappearScrollsToBottom 从其它页面切回终端（重新出现）时贴底。
func TestTermReappearScrollsToBottom(t *testing.T) {
	st := NewTermState("t-term-reappear")
	st.Resize(20, 6)
	for i := 0; i < 40; i++ {
		st.Feed([]byte("x\r\n"))
	}
	st.ScrollLines(4)

	app := &App{fonts: newTestCache(), scrolls: map[string]float32{}}
	prev := currentApp.Swap(app)
	defer currentApp.Store(prev)

	// 首帧：从未绘制过，不应改动回看偏移
	Terminal(st)
	if st.ScrollOffsetLines() != 4 {
		t.Fatalf("首帧不应改动回看偏移，实际 %d", st.ScrollOffsetLines())
	}
	// 一直在画（隔 1 帧）：不算切页
	st.markPainted(10)
	app.frameCount = 11
	Terminal(st)
	if st.ScrollOffsetLines() != 4 {
		t.Fatalf("连续绘制时不应贴底，实际 %d", st.ScrollOffsetLines())
	}
	// 隔了 30 帧（切页回来）：应贴底
	app.frameCount = 40
	Terminal(st)
	if st.ScrollOffsetLines() != 0 {
		t.Fatalf("切页回来应贴底，实际 %d", st.ScrollOffsetLines())
	}
}
