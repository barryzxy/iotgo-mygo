package datetime

import (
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
		t.Fatalf("click %q: %v", s, err)
	}
	tt.Frame()
}

// typeInto focuses the field labeled s and types text.
func typeInto(t *testing.T, tt *ui.Tester, s, text string) {
	t.Helper()
	click(t, tt, s)
	tt.Type(text)
	tt.Frame()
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

func render(view func()) { ui.Render(view, 400, 600, 1) }

// clockStart is the instant a Tester's clock starts from: package ui
// picks a fixed one after the Unix epoch so no test ever reads the wall
// clock, and a component that asks the window for the time sees this.
func clockStart() time.Time { return time.Unix(1_000_000, 0) }

// settles waits for a view to come to rest. It steps by frames rather
// than one long stretch, because a wake landing mid-animation starts
// another frame.
func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	for i := 0; i < 250 && (tt.FrameRequested() || tt.Animating()); i++ {
		tt.Advance(16 * time.Millisecond)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Errorf("%s still moving", what)
	}
}

// onMinute steps tt past the next whole minute: the clock starts at a fixed
// second within the minute, so a whole minute always crosses one boundary.
func onMinute(tt *ui.Tester) { tt.Advance(time.Minute) }

// baseline fills Recent with Swipe, which datetime never plays.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Swipe {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}
