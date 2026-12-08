package overlay

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// dialogWith renders a Modal and returns its close button.
func dialogWith(t *testing.T, o ModalOptions) ui.Rect {
	t.Helper()
	open := true
	tt := ui.NewTester(func() {
		Modal("Settings", &open, o, func() { ui.Text("Body") })
	}, 700, 500)
	tt.Advance(time.Second)
	return find(t, tt, "Close")
}

func TestModalWidth(t *testing.T) {
	narrow := dialogWith(t, ModalOptions{Width: 150})
	wide := dialogWith(t, ModalOptions{Width: 600})
	if narrow.X >= wide.X {
		t.Errorf("width 150 at %v stayed right of width 600 at %v", narrow, wide)
	}
	if wide.X >= 700 || wide.X <= 0 {
		t.Errorf("width 600 left the window: %v", wide)
	}
}

func TestModalConfirm(t *testing.T) {
	open, done, changed := false, 0, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		Modal("Profile", &open, ModalOptions{Confirm: "Save", Confirmed: func() { done++ }}, func() {
			ui.Text("Body")
		}).OnChange(func() { changed++ })
	}, 600, 400)
	before := baseline()
	open = true
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Save") {
		t.Fatalf("no action button: %q", tt.Texts())
	}
	click(t, tt, "Save")
	if open || done != 1 || changed != 1 {
		t.Fatalf("Save: open %v, done %d, changed %d", open, done, changed)
	}
	cues(t, before, sound.Open, sound.Tap, sound.Close)
}

func TestModalDangerCue(t *testing.T) {
	open := false
	tt := ui.NewTester(func() {
		Modal("Profile", &open, ModalOptions{Confirm: "Erase", Danger: true}, func() { ui.Text("Body") })
	}, 600, 400)
	before := baseline()
	open = true
	tt.Frame()
	tt.Advance(time.Second)
	click(t, tt, "Erase")
	if open {
		t.Fatalf("danger action left it open: %v", open)
	}
	cues(t, before, sound.Open, sound.Delete, sound.Close)
}

func TestModalFooter(t *testing.T) {
	open := true
	tt := ui.NewTester(func() {
		Modal("Profile", &open, ModalOptions{Confirm: "Save", Footer: func() { ui.Text("Custom") }}, func() {
			ui.Text("Body")
		})
	}, 600, 400)
	tt.Advance(time.Second)
	if !tt.HasText("Custom") || tt.HasText("Save") {
		t.Errorf("footer kept the default row: %q", tt.Texts())
	}
}

// A form whose answers are still being typed is not thrown away by a click
// outside it: KeepOpen holds it up, and the close button stays the way out.
func TestModalKeepOpen(t *testing.T) {
	open, changed := false, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		Modal("Draft", &open, ModalOptions{KeepOpen: true}, func() { ui.Text("Body") }).OnChange(func() { changed++ })
	}, 600, 400)
	before := baseline()
	open = true
	tt.Frame()
	settles(t, tt, "Modal")
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Draft"); !ok {
		t.Fatal("the panel is a dialog that assistive technology cannot name")
	}
	// A press on the dim asks nothing: the half-typed form stays up.
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	tt.Frame()
	if !open || !tt.HasText("Body") || changed != 0 {
		t.Fatalf("a press on the dim put a kept dialog away: open %v, changed %d", open, changed)
	}
	// The key does answer for someone: even a kept dialog goes away on Escape.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open || changed != 1 {
		t.Fatalf("Escape: open %v, changed %d", open, changed)
	}
	// One open, one close: holding the dialog up is not a second of either.
	cues(t, before, sound.Open, sound.Close)
}
