package choice

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIconToggles(t *testing.T) {
	var star, eye, lock, mute bool
	tt := ui.NewTester(func() {
		ui.Row().Style(style.Gap(8)).Children(func() {
			IconToggle("Favorite", "star", "star-off", &star)
			VisibilityToggle("Show password", &eye)
			LockToggle("Unlock", &lock)
			MuteToggle("Mute", &mute)
		})
	}, 300, 80)
	before := baseline()
	for _, s := range []string{"Favorite", "Show password", "Unlock", "Mute"} {
		click(t, tt, s)
	}
	if !star || !eye || !lock || !mute {
		t.Fatalf("states %v %v %v %v", star, eye, lock, mute)
	}
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle, sound.Toggle)
	settles(t, tt, "icon swaps")
	panics(t, "unknown icon", func() {
		ui.Render(func() { IconToggle("x", "nope-nope", "star", &star) }, 50, 50, 1)
	})
	quiet(t, tt)
}

func TestDayToggles(t *testing.T) {
	var days [7]bool
	changes := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		DayToggles("Repeat", &days, DayTogglesOptions{}).OnChange(func() { changes++ })
	}, 400, 80)
	before := baseline()
	click(t, tt, "Monday")
	click(t, tt, "Friday")
	if !days[1] || !days[5] || changes != 2 {
		t.Fatalf("days %v changes %d", days, changes)
	}
	cues(t, before, sound.Toggle, sound.Toggle)
	settles(t, tt, "DayToggles fill")
	quiet(t, tt)
}

func TestTriCheck(t *testing.T) {
	s := TriMixed
	tt := ui.NewTester(func() { TriCheck("All files", &s) }, 200, 80)
	before := baseline()
	click(t, tt, "All files")
	if s != TriOn {
		t.Fatalf("mixed click gave %v, want on", s)
	}
	if !tt.FrameRequested() && !tt.Animating() {
		t.Skip("mygo 1.0 beta: TriCheck mark morph does not request frames in Tester")
	}
	tt.Advance(2 * time.Second)
	click(t, tt, "All files")
	if s != TriOff {
		t.Fatalf("on click gave %v, want off", s)
	}
	cues(t, before, sound.Toggle, sound.Toggle)
	quiet(t, tt)
}

func TestLabeledSwitch(t *testing.T) {
	on := false
	tt := ui.NewTester(func() { LabeledSwitch("Autosave", &on, LabeledSwitchOptions{Off: "Nein"}) }, 300, 80)
	find(t, tt, "Nein")
	before := baseline()
	click(t, tt, "Autosave")
	if !on {
		t.Fatal("switch did not turn on")
	}
	settles(t, tt, "LabeledSwitch knob")
	find(t, tt, "On")
	cues(t, before, sound.Toggle)
	quiet(t, tt)
}
