package button

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func moveXY(tt *ui.Tester, x, y float32) { tt.MoveTo(pt(x, y)) }

func pressXY(tt *ui.Tester, x, y float32) { tt.Press(pt(x, y), 0) }

func releaseXY(tt *ui.Tester, x, y float32) { tt.Release(pt(x, y)) }

func find(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r
}

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !tt.FrameRequested() {
		return
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.FrameRequested() {
		t.Errorf("%s: animation never settled", what)
	}
}

// hostTick 让宿主写进字段的那一份赶上一次轮询：镜像桥每 16ms 读一回指针，
// 走完 200ms 再画一帧，绑定读到的就是宿主的新值而不是装配那一刻的旧值。
// settles 在这里不管用——它见没有帧在等就直接返回，而宿主写字段不打招呼。
func hostTick(tt *ui.Tester) {
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
}

// quiet guards what a 1.0 UI test must never leak: a read no watcher
// follows, an effect that can run no more, or a write to a signal the
// component was not handed. They only turn up once a window has been
// driven a while, so every test asks at its end.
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

func baseline() []sound.Cue {
	sound.ResetRecent()
	for range 31 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

func appended(before []sound.Cue, want ...sound.Cue) bool {
	if len(before) != 31 {
		return false
	}
	filler := before[0]
	for _, cue := range before {
		if cue != filler {
			return false
		}
	}
	for _, cue := range want {
		if cue == filler {
			return false
		}
	}
	after := sound.Recent()
	if slices.Equal(before, after) {
		return len(want) == 0
	}
	start := 0
	for start < len(after) && after[start] == filler {
		start++
	}
	added := after[start:]
	if len(want) == 0 {
		return len(added) == 0
	}
	matched := 0
	for _, cue := range added {
		if matched < len(want) && cue == want[matched] {
			matched++
		}
	}
	return matched == len(want)
}

func TestAppendedRequiresNewCue(t *testing.T) {
	sound.ResetRecent()
	before := baseline()
	if appended(before, sound.Tap) {
		t.Error("unchanged history passed")
	}
	sound.Play(sound.Tap)
	if !appended(before, sound.Tap) {
		t.Error("new cue was not found")
	}
}

func TestAppendedRejectsHistoricalCue(t *testing.T) {
	before := baseline()
	sound.Play(sound.Open)
	if appended(before, sound.Tap) {
		t.Error("old Tap counted as new")
	}
	if appended(before) {
		t.Error("unexpected Open was accepted")
	}
	if !appended(before, sound.Open) {
		t.Error("new Open was not found")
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
