package desktop

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// focusHolds clicks name, makes room above the view, then presses Space:
// the press must reach the same action, so the two clicks play two cues.
func focusHolds(t *testing.T, what, name string, more *ui.Signal[bool], view func()) {
	t.Helper()
	tt := ui.NewTester(padded(func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			// Room above pushes the view down without remaking it, as a
			// line of copy above it does: the elements stay.
			ui.Show(more.Get, func() { ui.Box().Style(style.Width(style.Fill), style.Height(120)) })
			view()
		})
	}), 520, 700)
	settles(t, tt)
	before := baseline()
	click(t, tt, name)
	more.Set(true)
	tt.Frame()
	settles(t, tt)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if got := heard(before); len(got) != 2 {
		t.Errorf("%s: %d activations after copy appeared, want 2", what, len(got))
	}
}

func TestActionsKeepFocus(t *testing.T) {
	focusHolds(t, "ProgressWindow", "Cancel", ui.NewSignal(false), func() {
		ProgressWindow("Export", 3, 10, ProgressWindowOptions{})
	})
	focusHolds(t, "UpdatePrompt", "Install update", ui.NewSignal(false), func() {
		UpdatePrompt("Glaze", "3.2", nil, UpdatePromptOptions{})
	})
}

func TestStatusBarLongFactsWrap(t *testing.T) {
	left := []StatusItem{{Icon: "cloud", Text: "Everything is synced to the studio", Tone: 1}}
	right := []StatusItem{{Icon: "flame", Text: "Three firings scheduled for today", Tone: 2}}
	tt := ui.NewTester(padded(within(320, func() { StatusBar(left, right) })), 520, 400)
	settles(t, tt)
	a := rectOf(t, tt, left[0].Text)
	b := rectOf(t, tt, right[0].Text)
	inside(t, "left fact", a, 10, 330)
	inside(t, "right fact", b, 10, 330)
	if a.Y < b.Y+b.H && b.Y < a.Y+a.H && a.X < b.X+b.W && b.X < a.X+a.W {
		t.Errorf("facts overlap: %v and %v", a, b)
	}
}

func TestWifiItemEmpty(t *testing.T) {
	current := ""
	tt := ui.NewTester(padded(func() { WifiItem(nil, &current, WifiItemOptions{}) }), 520, 500)
	settles(t, tt)
	click(t, tt, "Wi-Fi")
	settles(t, tt)
	if !exact(tt, "No networks found") {
		t.Errorf("empty menu shows %q", tt.Texts())
	}
}
