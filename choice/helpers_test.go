package choice

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func find(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r
}

func click(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatal(err)
	}
}

func pressAt(tt *ui.Tester, x, y float32) {
	tt.Press(ui.Point{X: x, Y: y}, 0)
}

func releaseAt(tt *ui.Tester, x, y float32) {
	tt.Release(ui.Point{X: x, Y: y})
}

func moveAt(tt *ui.Tester, x, y float32) {
	tt.MoveTo(ui.Point{X: x, Y: y})
}

func clickAt(tt *ui.Tester, x, y float32) {
	tt.ClickAt(ui.Point{X: x, Y: y})
}

func scrollAt(tt *ui.Tester, x, y, dx, dy float32) {
	tt.Scroll(ui.Point{X: x, Y: y}, dx, dy)
}

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !tt.FrameRequested() && !tt.Animating() {
		t.Errorf("%s: no animation", what)
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || tt.Animating() {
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

// hush settles the picture and hands back its pixels, so a later host
// write can be compared against a frame that has come to rest. It pushes
// time rather than calling settles: the rest this measures is the absence
// of animation, which settles would report as a missing one.
func hush(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	tt.Advance(2 * time.Second)
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(200 * time.Millisecond)
	if !bytes.Equal(a, tt.Image().Pix) {
		t.Fatal("picture still moving before the host write")
	}
	return a
}

// moved reports that a host write made outside the view reached the
// picture: a mirror that only runs one way leaves the frame as it was.
func moved(t *testing.T, tt *ui.Tester, a []byte) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if bytes.Equal(a, tt.Image().Pix) {
		t.Error("picture did not follow the host write")
	}
}

// baseline fills Recent with Swipe so later cues show.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

// played lists the cues since baseline.
func played(before []sound.Cue) []sound.Cue {
	after := sound.Recent()
	i := 0
	for i < len(after) && after[i] == sound.Swipe {
		i++
	}
	if len(before) != 32 || slices.Equal(before, after) {
		return nil
	}
	return after[i:]
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	if got := played(before); !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

// quiet 是 1.0 UI 测试的常设关卡：没有 watcher 的读、再也跑不到第二次的
// effect、写不属于自己信号，都要在这里拦下。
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
