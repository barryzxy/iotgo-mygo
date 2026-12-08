package desktop

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// buildOf is the last padded view's build signal: a 1.0 view draws once, its
// props plain values, so a test that changes one bumps this to draw again.
var buildOf *ui.Signal[int]

func padded(view func()) func() {
	return func() {
		build := ui.NewSignal(0)
		buildOf = build
		ui.Column().Style(style.Padding(10), style.Gap(8)).Children(func() {
			ui.DynamicOn(build.Get, func(int) { view() })
		})
	}
}

// rebuilt draws the padded view again, for a prop a test changed.
func rebuilt(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if buildOf == nil {
		t.Fatal("rebuilt before any padded view")
	}
	buildOf.Set(buildOf.Peek() + 1)
	tt.Frame()
}

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(2 * time.Second)
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

// baseline fills history with Warning, which desktop never plays.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

// heard lists cues played since baseline.
func heard(before []sound.Cue) []sound.Cue {
	after := sound.Recent()
	if len(before) != 32 || slices.Equal(before, after) {
		return nil
	}
	i := 0
	for i < len(after) && after[i] == sound.Warning {
		i++
	}
	return after[i:]
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	if got := heard(before); !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

func exact(tt *ui.Tester, s string) bool { return slices.Contains(tt.Texts(), s) }

func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.Render(view, 600, 600, 1)
}

func rectOf(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q missing: %q", name, tt.Texts())
	}
	return r
}

// swapUnderPress presses name, reorders, then releases there. The reorder
// needs the host to draw again: a 1.0 view is made once, so nothing moves
// under the pointer until the test rebuilds it.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	r := rectOf(t, tt, name)
	at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(at, 0)
	reorder()
	rebuilt(t, tt)
	tt.Release(at)
	tt.Frame()
}

func within(w float32, view func()) func() {
	return func() { ui.Column().Style(style.Width(w)).Children(func() { view() }) }
}

// inside fails when r leaves left..right.
func inside(t *testing.T, name string, r ui.Rect, left, right float32) {
	t.Helper()
	if r.W <= 0 || r.X < left-0.5 || r.X+r.W > right+0.5 {
		t.Errorf("%s spans %.1f..%.1f, outside %.1f..%.1f", name, r.X, r.X+r.W, left, right)
	}
}
