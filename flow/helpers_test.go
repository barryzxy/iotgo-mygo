package flow

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// pt is a place the pointer is put at, which is what a Tester's moves,
// presses and clicks ask for since 1.0 took the two numbers as one.
func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func moveXY(tt *ui.Tester, x, y float32) { tt.MoveTo(pt(x, y)) }

func pressXY(tt *ui.Tester, x, y float32) { tt.Press(pt(x, y), 0) }

func releaseXY(tt *ui.Tester, x, y float32) { tt.Release(pt(x, y)) }

func clickXY(tt *ui.Tester, x, y float32) { tt.ClickAt(pt(x, y)) }

// scrolled is how far the canvas stands from the board's start. The screen
// makes its own scroll state as it is built, so a view that was never
// drawn is asked for nothing.
func scrolled(view *View) (float32, float32) {
	sc := view.scroll()
	return sc.X(), sc.Y()
}

// scrollTheCanvas moves the canvas as an operator would with a scrollbar,
// and lets a frame pass so the screen sees it.
func scrollTheCanvas(tt *ui.Tester, view *View, x, y float32) {
	view.scroll().ScrollTo(x, y)
	tt.Advance(time.Second)
	tt.Frame()
}

// quiet checks what a 1.0 screen must leave behind: nothing read where it is
// not followed, no effect written where none can run again, and no signal
// written by a hand that does not own it.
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

// baseline fills Recent with Warning, which flow never plays.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

// cues checks what flow played since baseline, oldest first.
func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Warning {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}
