package motion

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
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

func framePending(tt *ui.Tester) bool { return tt.FrameRequested() || tt.Animating() }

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

// hostTick 让宿主写进字段的那一份赶上一次轮询：镜像桥每 16ms 读一回指针，
// 推进 200ms 再画一帧，绑定读到的才是宿主的新值。settles 在这里不管用——
// 它见没有帧在等就直接返回，而宿主写字段不打招呼。
func hostTick(tt *ui.Tester) {
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
}

// loops checks that frames keep coming.
func loops(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(3 * time.Second)
	if !tt.FrameRequested() && !tt.Animating() {
		t.Errorf("%s: loop stopped", what)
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

func render(view func()) { ui.Render(view, 200, 200, 1) }

// dot is a labeled accent square.
func dot() {
	ui.Box().Style(style.Width(40), style.Height(40), style.Background(style.Palette.Accent)).Label("dot")
}

// tinted reports whether the frame pixel is exactly k.
func tinted(tt *ui.Tester, x, y int, k style.Color) bool {
	p := tt.Image().RGBAAt(x, y)
	return p.R == k.R && p.G == k.G && p.B == k.B
}

// inked counts pixels in r that differ from the background.
func inked(tt *ui.Tester, r ui.Rect) int {
	bg, img, n := ui.LightTheme().Background, tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); p.R != bg.R || p.G != bg.G || p.B != bg.B {
				n++
			}
		}
	}
	return n
}

// baseline fills Recent with Error, which motion never plays.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Error)
	}
	return sound.Recent()
}

func played(before []sound.Cue) []sound.Cue {
	after := sound.Recent()
	if len(before) != 32 || slices.Equal(before, after) {
		return nil
	}
	i := 0
	for i < len(after) && after[i] == sound.Error {
		i++
	}
	return after[i:]
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	if got := played(before); !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

// quiet checks that the frames left no read, effect or write out of bounds.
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
