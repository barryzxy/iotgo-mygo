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
	tt := ui.NewTester(func(c *ui.Context) {
		Modal(c, "Settings", &open, o, func() { ui.Text(c, "Body") })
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
	tt := ui.NewTester(func(c *ui.Context) {
		if Modal(c, "Profile", &open, ModalOptions{Confirm: "Save", Confirmed: func() { done++ }}, func() {
			ui.Text(c, "Body")
		}).Changed() {
			changed++
		}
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
	tt := ui.NewTester(func(c *ui.Context) {
		Modal(c, "Profile", &open, ModalOptions{Confirm: "Erase", Danger: true}, func() { ui.Text(c, "Body") })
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
	tt := ui.NewTester(func(c *ui.Context) {
		Modal(c, "Profile", &open, ModalOptions{Confirm: "Save", Footer: func() { ui.Text(c, "Custom") }}, func() {
			ui.Text(c, "Body")
		})
	}, 600, 400)
	tt.Advance(time.Second)
	if !tt.HasText("Custom") || tt.HasText("Save") {
		t.Errorf("footer kept the default row: %q", tt.Texts())
	}
}
