package input

import (
	"image"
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

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	// 1.0 只在有东西在动时才要帧，所以一次就落定的变化不算失败；
	// 不能留下的是永远落不定的那一种。
	if !tt.FrameRequested() && !tt.Animating() {
		return
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Errorf("%s: animation never settled", what)
	}
}

// wantChecked 断言一颗控件的勾选态，但先把手挪回角落再读。
// 带 Tooltip 的件在被指着时会把提示浮到最上层，而 Tester.find 自顶层往下走、
// 又取同文字的第一个节点，读回来的 Checked 就永远是 false。
func wantChecked(t *testing.T, tt *ui.Tester, s string, want bool) {
	t.Helper()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(time.Second)
	if got := tt.Checked(s); got != want {
		t.Errorf("%q 勾选态 = %v, 期望 %v", s, got, want)
	}
}

// quiet 结掉这一趟的三份巡检报告：未跟踪的读数、永不复跑的副作用、越权的写。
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

func rectChanged(a, b *image.RGBA, x0, y0, x1, y1 int) bool {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return true
			}
		}
	}
	return false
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

func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

func appended(before []sound.Cue, want ...sound.Cue) bool {
	if len(before) != 32 {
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
