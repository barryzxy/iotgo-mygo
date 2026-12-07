package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 探针 D：装配时取一次 Transitioning()，之后按帧读，会不会真的报「在动」。
func TestProbeMoving(t *testing.T) {
	var tr []bool
	x := ui.NewSignal(float32(0))
	tt := ui.NewTester(func() {
		b := ui.Box().Label("Knob").Style(
			style.Width(40), style.Height(40), style.X(x),
			ui.Animate(&ui.Transition{Animation: ui.Bouncy, Pose: true}),
		)
		moving := b.Transitioning()
		b.DrawOver(func(_ *ui.Painter, _ ui.Rect) { tr = append(tr, moving.Peek()) })
	}, 300, 200)
	tt.Advance(16 * time.Millisecond)
	t.Logf("起手 tr=%+v", tr)
	x.Set(120)
	tt.Advance(50 * time.Millisecond)
	t.Logf("动中 tr=%+v animating=%v", tr, tt.Animating())
	tt.Advance(2 * time.Second)
	t.Logf("落定 末值=%v 长度=%d animating=%v pending=%v", tr[len(tr)-1], len(tr), tt.Animating(), tt.FrameRequested())
	tt.Advance(10 * time.Second)
	t.Logf("再 10s 末值=%v 长度=%d animating=%v pending=%v", tr[len(tr)-1], len(tr), tt.Animating(), tt.FrameRequested())
}
