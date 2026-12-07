package button

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestButtonGroup(t *testing.T) {
	selected := 0
	tt := ui.NewTester(func() {
		ButtonGroup([]string{"A", "B"}, &selected)
	}, 300, 200)
	taps := baseline()
	if err := tt.Click("B"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 || !appended(taps, sound.Tap) {
		t.Errorf("selected %d, cues %v", selected, sound.Recent())
	}
	panics(t, "ButtonGroup items", func() { ui.Render(func() { ButtonGroup(nil, new(int)) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestToggleButton(t *testing.T) {
	on := false
	tt := ui.NewTester(func() {
		Toggle("Bold", &on)
	}, 300, 200)
	taps := baseline()
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !on || !appended(taps, sound.Toggle) {
		t.Errorf("on %v", on)
	}
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if on || !appended(taps, sound.Toggle, sound.Toggle) {
		t.Errorf("off %v", on)
	}
	panics(t, "Toggle state", func() { ui.Render(func() { Toggle("Bold", nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestLoadingButton(t *testing.T) {
	busy := ui.NewSignal(false)
	clicks := 0
	tt := ui.NewTester(func() {
		b := LoadingButton("Save", busy, LoadingButtonOptions{})
		kit.Click(b, sound.Tap, func() {
			clicks++
		})
	}, 300, 200)
	tt.Frame()
	idle := find(t, tt, "Save").W
	taps := baseline()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 || !appended(taps, sound.Tap) {
		t.Fatal("idle click failed")
	}
	busy.Set(true)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("spinner did not start")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if find(t, tt, "Save").W == idle {
		t.Error("busy content did not change width")
	}
	if clicks != 1 || !appended(taps, sound.Tap) || !tt.FrameRequested() {
		t.Error("busy button clicked or spinner stopped")
	}
	quiet(t, tt)
}

func TestConfirmButton(t *testing.T) {
	tt := ui.NewTester(func() {
		ConfirmButton("Delete", ConfirmButtonOptions{})
	}, 300, 200)
	warnings, deletes := baseline(), baseline()
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Sure?") || !appended(warnings, sound.Warning) {
		t.Error("first click did not arm")
	}
	if err := tt.Click("Sure?"); err != nil {
		t.Fatal(err)
	}
	if !appended(deletes, sound.Delete) {
		t.Error("second click did not confirm")
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(3 * time.Second)
	if !tt.HasText("Delete") || !appended(deletes, sound.Delete) {
		t.Error("armed button did not time out")
	}
	quiet(t, tt)
}

func TestHoldButton(t *testing.T) {
	tt := ui.NewTester(func() {
		HoldButton("Hold", HoldButtonOptions{Duration: 100 * time.Millisecond})
	}, 300, 200)
	r := find(t, tt, "Hold")
	successes := baseline()
	pressXY(tt, r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(150 * time.Millisecond)
	if !appended(successes, sound.Success) {
		t.Error("hold did not complete")
	}
	releaseXY(tt, r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(150 * time.Millisecond)
	pressXY(tt, r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(150 * time.Millisecond)
	releaseXY(tt, r.X+r.W/2, r.Y+r.H/2)
	if !appended(successes, sound.Success, sound.Success) {
		t.Error("second hold did not complete")
	}
	quiet(t, tt)
}

func TestHoldButtonReducedMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		HoldButton("Hold", HoldButtonOptions{Duration: 100 * time.Millisecond})
	}, 300, 200)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	r := find(t, tt, "Hold")
	successes := baseline()
	pressXY(tt, r.X+r.W/2, r.Y+r.H/2)
	defer releaseXY(tt, r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(50 * time.Millisecond)
	if appended(successes, sound.Success) {
		t.Fatal("hold completed at press")
	}
	tt.Advance(60 * time.Millisecond)
	if !appended(successes, sound.Success) {
		t.Error("hold did not complete at its duration")
	}
	quiet(t, tt)
}

func TestCopyButton(t *testing.T) {
	tt := ui.NewTester(func() { CopyButton("Copy", "copy me") }, 300, 200)
	pops := baseline()
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "copy me" || !appended(pops, sound.Pop) {
		t.Errorf("clipboard %q, cues %v", tt.Clipboard(), sound.Recent())
	}
	tt.Advance(2 * time.Second)
	quiet(t, tt)
}

func TestShareButton(t *testing.T) {
	selected := -1
	tt := ui.NewTester(func() {
		ShareButton("Share", []string{"Email", "Copy link"}, &selected)
	}, 300, 200)
	if err := tt.Click("Share"); err != nil {
		t.Fatal(err)
	}
	if len(tt.Menu()) != 2 {
		t.Errorf("menu %q", tt.Menu())
	}
	taps := baseline()
	if err := tt.ChooseMenuItem("Email"); err != nil {
		t.Fatal(err)
	}
	if selected != 0 || !appended(taps, sound.Tap) {
		t.Errorf("selected %d, cues %v", selected, sound.Recent())
	}
	panics(t, "ShareButton targets", func() { ui.Render(func() { ShareButton("Share", nil, new(int)) }, 10, 10, 1) })
	quiet(t, tt)
}
