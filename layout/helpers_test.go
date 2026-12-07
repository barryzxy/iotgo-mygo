package layout

import (
	"image"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// quiet guards what a 1.0 UI test must never leak: a read no watcher
// follows, an effect that can run no more, or a write to a signal the
// component was not handed.
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("effects that never run again: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("writes to signals not owned: %v", got)
	}
}

func near(img *image.RGBA, x, y int, want style.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

func lum(img *image.RGBA, x, y int) int {
	p := img.RGBAAt(x, y)
	return int(p.R)*2126 + int(p.G)*7152 + int(p.B)*722
}

// count is how often a cue was heard of the last ones played.
func count(cue sound.Cue) int {
	n := 0
	for _, c := range sound.Recent() {
		if c == cue {
			n++
		}
	}
	return n
}

// fresh takes the baseline of a cue over an empty record. Only the last
// thirty-two are kept, so a count of a history already full would be even
// after the cue went out: the oldest is dropped as the new one
// is appended, which reads as a cue that never played.
func fresh(cue sound.Cue) int {
	sound.ResetRecent()
	return count(cue)
}

func find(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r
}

func framePending(tt *ui.Tester) bool {
	return tt.FrameRequested() || tt.Animating()
}

func point(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func movePtr(tt *ui.Tester, x, y float32) { tt.MoveTo(point(x, y)) }

func pressPtr(tt *ui.Tester, x, y float32) { tt.PressButton(point(x, y), 0, 1) }

func releasePtr(tt *ui.Tester, x, y float32) { tt.ReleaseButton(point(x, y), 0) }

// settles waits out an in-flight animation when one was requested.
func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !framePending(tt) {
		return
	}
	tt.Advance(2 * time.Second)
	if framePending(tt) {
		t.Errorf("%s: animation never settled", what)
	}
}

func panics(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	fn()
}

func abs(v float32) float32 { return max(v, -v) }
