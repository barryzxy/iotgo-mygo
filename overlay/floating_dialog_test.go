package overlay

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestFloatingDialogDrag(t *testing.T) {
	open, at, changed := true, ui.Point{X: 40, Y: 40}, 0
	tt := newView(t, func() {
		FloatingDialog("Match", &open, &at, FloatingDialogOptions{Width: 200, MaxHeight: 240}, func() {
			ui.Text("Body")
		}).OnChange(func() { changed++ })
	}, 800, 600)
	settles(t, tt, "dialog")
	r := find(t, tt, "Body")
	before := baseline()
	pull(tt, r.X-20, r.Y-20, 120, 80, 10)
	settles(t, tt, "moved")
	if at.X <= 40 && at.Y <= 40 {
		t.Fatalf("drag did not move panel: at %+v", at)
	}
	cues(t, before, sound.Drop)
	// 宿主把点位挪回靠近原点的一角（恢复记住的位置）：面板要跟着走。旧桥只有
	// 信号写回宿主那一头，视图对宿主的改动始终听不到。
	from := find(t, tt, "Body")
	at = ui.Point{X: 20, Y: 20}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	settles(t, tt, "host moved")
	if to := find(t, tt, "Body"); to.X > from.X-60 {
		t.Errorf("宿主写 at %+v 后面板只从 %v 挪到 %v", at, from, to)
	}
}

// 翻开的那一下响一声 open，页面重装配多少轮都不再重响。回归的是史密斯图那个钉住
// 读数的浮层：宿主连着端口时每半秒推一格 rev 整页重来，ui.Watch 的第一趟 apply 把
// prev 给成零值，本来开着的弹层于是每轮都被当成「刚从关上翻开」，open 一声接一声。
func TestFloatingDialogCuesOncePerOpening(t *testing.T) {
	open := false
	at := ui.Point{X: 40, Y: 40}
	rev := ui.NewSignal(0)
	before := baseline()
	tt := newView(t, func() {
		ui.DynamicOn(rev.Get, func(int) {
			FloatingDialog("Match", &open, &at, FloatingDialogOptions{Width: 200, MaxHeight: 240}, func() {
				ui.Text("Body")
			})
		})
	}, 800, 600)
	tt.Frame()
	cues(t, before)
	// 宿主翻开标记：poll 把它带进信号，这才是要响的那一下。
	open = true
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	cues(t, before, sound.Open)
	if !tt.HasText("Body") {
		t.Fatal("the dialog did not come up")
	}
	// 整页重装配三轮，弹层一直开着，谁也没翻动它。
	for i := 1; i <= 3; i++ {
		rev.Set(i)
		tt.Frame()
	}
	cues(t, before, sound.Open)
	settles(t, tt, "dialog")
}
