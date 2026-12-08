package game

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

// buildOf is the build signal of the padded view made last: a 1.0 view
// draws once and its props are plain values, so a test that changes one
// bumps this to draw again, its own view only.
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
func rebuilt(tt *ui.Tester) {
	if buildOf == nil {
		panic("game: rebuilt before any padded view")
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

func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Error)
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
	for i < len(after) && after[i] == sound.Error {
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

// swapUnderPress presses name, reorders, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q missing: %q", name, tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	reorder()
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
}

func drag(tt *ui.Tester, from, to ui.Rect) {
	tt.Drag(from.Center(), to.Center())
	tt.Frame()
}

// fixed is a Rand that always answers n.
func fixed(n int) func(int) int { return func(int) int { return n } }
