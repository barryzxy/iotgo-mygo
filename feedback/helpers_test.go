package feedback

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

// settles checks that something moves, then rests.
func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !tt.FrameRequested() && !tt.Animating() {
		return
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Errorf("%s: animation never settled", what)
	}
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

// tinted reports whether the frame pixel is exactly k.
func tinted(tt *ui.Tester, x, y int, k style.Color) bool {
	p := tt.Image().RGBAAt(x, y)
	return p.R == k.R && p.G == k.G && p.B == k.B
}

// baseline fills Recent with Swipe so later cues show.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

func played(before []sound.Cue) []sound.Cue {
	after := sound.Recent()
	if len(before) != 32 || slices.Equal(before, after) {
		return nil
	}
	i := 0
	for i < len(after) && after[i] == sound.Swipe {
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
