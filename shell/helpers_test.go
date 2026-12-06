package shell

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// fakeWindow is the part of a window a Frame drives, with the calls recorded.
type fakeWindow struct {
	invalidations int
	minimized     int
	toggles       int
	closed        int
	title         string
	maximal       bool
}

func (w *fakeWindow) Invalidate() { w.invalidations++ }
func (w *fakeWindow) Minimize()   { w.minimized++ }
func (w *fakeWindow) ToggleMaximize() {
	w.toggles++
	w.maximal = !w.maximal
}
func (w *fakeWindow) IsMaximized() bool { return w.maximal }
func (w *fakeWindow) Close()            { w.closed++ }
func (w *fakeWindow) Title() string {
	if w.title == "" {
		return "Example"
	}
	return w.title
}

func fixture(o SidebarOptions) (*Frame, *fakeWindow) {
	if o.Side == nil {
		o.Side = func(c *ui.Context) { ui.Text(c, "Navigation") }
	}
	if o.Content == nil {
		o.Content = func(c *ui.Context) { ui.Text(c, "Document") }
	}
	f := newFrame(o)
	w := &fakeWindow{}
	f.host = w
	return f, w
}

// still runs frames until the chrome stops moving.
func still(tt *ui.Tester) {
	for range 12 {
		tt.Advance(time.Second)
	}
}

func click(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatal(err)
	}
}

func has(tt *ui.Tester, s string) bool {
	_, ok := tt.Find(s)
	return ok
}

// baseline fills Recent with Swipe, which the shell never plays.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

// cues checks what the shell played since baseline, oldest first.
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
