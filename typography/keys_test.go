package typography

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestKbd(t *testing.T) {
	pressed := false
	tt := ui.NewTester(func() { Kbd("S", pressed) }, 300, 200)
	before := find(t, tt, "S").Y
	pressed = true
	tt.Frame()
	pressed = false
	if !tt.FramePending() {
		t.Fatal("match did not start the press")
	}
	tt.Advance(60 * time.Millisecond)
	if got := find(t, tt, "S").Y; got <= before {
		t.Errorf("cap moved from %v to %v", before, got)
	}
	settles(t, tt, "Kbd release")
	if got := find(t, tt, "S").Y; got != before {
		t.Errorf("cap rests at %v, want %v", got, before)
	}
}

func TestKeyboardHintsAllowShortcuts(t *testing.T) {
	s, combo := 0, 0
	tt := ui.NewTester(func() {
		Kbd("S", false)
		KeyCombo([]string{"Ctrl", "K"}, false)
		// TODO(mygo 1.0): this handler changes s, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Shortcut(0, ui.KeyS, func() {
			s++
		})
		// TODO(mygo 1.0): this handler changes combo, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Shortcut(ui.Cmd, ui.KeyK, func() {
			combo++
		})
	}, 300, 200)
	tt.Key(0, ui.KeyS)
	tt.Key(ui.Cmd, ui.KeyK)
	if s != 1 || combo != 1 {
		t.Errorf("application actions: S %d, combo %d", s, combo)
	}
}

func TestKeyCombo(t *testing.T) {
	matched := false
	tt := ui.NewTester(func() {
		KeyCombo([]string{"Ctrl", "K"}, matched)
	}, 300, 200)
	ctrl, k := find(t, tt, "Ctrl").Y, find(t, tt, "K").Y
	matched = true
	tt.Frame()
	matched = false
	tt.Advance(60 * time.Millisecond)
	if find(t, tt, "Ctrl").Y <= ctrl {
		t.Error("first cap did not press")
	}
	if find(t, tt, "K").Y != k {
		t.Error("second cap pressed before its turn")
	}
	tt.Advance(60 * time.Millisecond)
	if find(t, tt, "K").Y <= k {
		t.Error("second cap did not press")
	}
	settles(t, tt, "KeyCombo")
	if find(t, tt, "Ctrl").Y != ctrl || find(t, tt, "K").Y != k {
		t.Error("caps did not return to rest")
	}
	panics(t, "KeyCombo labels", func() {
		ui.Render(func() { KeyCombo(nil, false) }, 10, 10, 1)
	})
}
