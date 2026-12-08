package schedule

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func padded(view func()) func() {
	return func() { ui.Column().Style(s.Padding(10), s.Gap(8)).Children(func() { view() }) }
}

// clockStart is the instant a Tester's clock starts from when the test does not
// say otherwise: package ui picks a fixed one after the Unix epoch so no test
// ever reads the wall clock. A component that asks the window for the time
// (Context.Now) sees this, so a test that wants events counted against the
// clock either writes its times around it or hands the same instant to
// ui.NewTesterWith as ui.TesterOptions{Now: …}.
func clockStart() time.Time { return time.Unix(1_000_000, 0) }

// settles waits for a view to come to rest. It steps by frames rather
// than in one long stretch, because a tick landing while a digit roll
// (kit.Numeric) is still moving starts another one: cutting the wait short
// or ending it mid-roll both read as "not settled". Four seconds is the
// ceiling - a clock that ticks re-arms once a second, so a view still
// asking for frames by then is animating for good. A view waiting only on
// a timer asks for no frame, so a ticking clock is at rest.
func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for i := 0; i < 250 && (tt.FrameRequested() || tt.Animating()); i++ {
		tt.Advance(16 * time.Millisecond)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Error("animation did not settle")
	}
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
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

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

func testEvent() Event {
	return Event{ID: "e1", Title: "Design review", Place: "Room A",
		Start: time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 10, 23, 11, 0, 0, 0, time.UTC)}
}

func testDays() []time.Time {
	days := make([]time.Time, 7)
	for i := range days {
		days[i] = time.Date(2026, 10, 19+i, 0, 0, 0, 0, time.UTC)
	}
	return days
}
