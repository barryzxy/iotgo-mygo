package button

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBinaryIconButtons(t *testing.T) {
	cases := []struct {
		name  string
		label string
		loops bool
		build func(*ui.Context, *bool) ui.Element
	}{
		{"ThemeToggle", "Toggle theme", false, func(on *bool) ui.Element { return ThemeToggle(on, ThemeToggleOptions{}) }},
		{"VoiceButton", "Voice", true, func(on *bool) ui.Element { return VoiceButton(on, VoiceButtonOptions{}) }},
		{"PlayButton", "Play", false, func(on *bool) ui.Element { return PlayButton(on, PlayButtonOptions{}) }},
		{"ExpandButton", "Expand", false, func(on *bool) ui.Element { return ExpandButton(on, ExpandButtonOptions{}) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			on, changed := false, 0
			tt := ui.NewTester(func() {
				if tc.build(&on).Changed() {
					changed++
				}
			}, 300, 200)
			before := baseline()
			if err := tt.Click(tc.label); err != nil {
				t.Fatal(err)
			}
			if !on || changed != 1 || !appended(before, sound.Toggle) {
				t.Errorf("on %v, changed %d", on, changed)
			}
			if tc.loops {
				if !tt.FramePending() {
					t.Error("active rings did not loop")
				}
			} else {
				settles(t, tt, tc.name)
			}
			if err := tt.Click(tc.label); err != nil {
				t.Fatal(err)
			}
			settles(t, tt, tc.name+" off")
			if on || changed != 2 {
				t.Errorf("off %v, changed %d", on, changed)
			}
		})
	}
}

func TestSortButton(t *testing.T) {
	direction, changed := SortNone, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if SortButton("Sort", &direction).Changed() {
			changed++
		}
	}, 300, 200)
	before := baseline()
	for _, want := range []SortDirection{SortAscending, SortDescending, SortNone} {
		if err := tt.Click("Sort"); err != nil {
			t.Fatal(err)
		}
		if direction != want {
			t.Fatalf("direction %v, want %v", direction, want)
		}
	}
	settles(t, tt, "SortButton")
	if changed != 3 || !appended(before, sound.Tick, sound.Tick, sound.Tick) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
	panics(t, "SortButton direction", func() {
		ui.Render(func() { d := SortDirection(9); SortButton("Sort", &d) }, 10, 10, 1)
	})
}

func TestRefreshButton(t *testing.T) {
	refreshing, clicks := false, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): this handler changes clicks, refreshing, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		RefreshButton("Refresh", refreshing).OnClick(func() {
			clicks++
			refreshing = true
		})
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 || !refreshing || !appended(before, sound.Tap) || !tt.FramePending() {
		t.Error("refresh did not start its loop")
	}
	refreshing = false
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Error("refresh loop did not stop")
	}
}

func TestShortcutButton(t *testing.T) {
	changed := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if ShortcutButton("Command", "mod+k", ShortcutButtonOptions{}).Changed() {
			changed++
		}
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Command"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyK)
	if changed != 2 || !appended(before, sound.Tap, sound.Tap) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
	panics(t, "ShortcutButton keys", func() {
		ui.Render(func() { ShortcutButton("Command", "", ShortcutButtonOptions{}) }, 10, 10, 1)
	})
}

func TestShortcutButtonDisabledAncestor(t *testing.T) {
	changed := 0
	tt := ui.NewTester(func() {
		ui.Column().Disabled(true).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if ShortcutButton("Command", "mod+k", ShortcutButtonOptions{}).Changed() {
				changed++
			}
		})
	}, 300, 200)
	before := baseline()
	tt.Key(ui.Cmd, ui.KeyK)
	if changed != 0 || !appended(before) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
}

func TestSlideConfirmCatchSpring(t *testing.T) {
	changed := 0
	var accent s.Color
	tt := ui.NewTester(func() {
		accent = s.Palette.Accent
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if SlideConfirm("Slide to confirm", SlideConfirmOptions{}).Changed() {
			changed++
		}
	}, 300, 200)
	tt.Press(20, 20)
	tt.Move(60, 20)
	tt.Release(60, 20)
	tt.Advance(50 * time.Millisecond)
	position := func() int {
		for x := 0; x < 300; x++ {
			if near(tt.Image(), x, 20, accent) {
				return x
			}
		}
		return -1
	}
	before := position()
	if before < 0 {
		t.Fatal("thumb was not visible")
	}
	tt.Press(float32(before), 20)
	tt.Move(float32(before+5), 20)
	if after := position(); after < before-1 {
		t.Fatalf("thumb jumped from %d to %d", before, after)
	}
	tt.Move(270, 20)
	tt.Release(270, 20)
	tt.Advance(2 * time.Second)
	if changed != 1 {
		t.Error("caught drag did not confirm")
	}
}

func TestShortcutButtonNested(t *testing.T) {
	changed := 0
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if ShortcutButton("Command", "mod+k", ShortcutButtonOptions{}).Changed() {
				changed++
			}
			ui.Button("Focus").AutoFocus()
		})
	}, 300, 200)
	before := baseline()
	tt.Key(ui.Cmd, ui.KeyK)
	if changed != 1 || !appended(before, sound.Tap) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
}

func TestShortcutButtonDisabled(t *testing.T) {
	changed := 0
	tt := ui.NewTester(func() {
		b := ShortcutButton("Command", "mod+k", ShortcutButtonOptions{Disabled: true})
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if b.Changed() {
			changed++
		}
	}, 300, 200)
	before := baseline()
	tt.Key(ui.Cmd, ui.KeyK)
	if changed != 0 || !appended(before) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
}

// TestShortcutButtonBareKey 守住委托后的两件事：画交给 Button 了，裸键的角标得照样
// 贴在左上角；而本件独有的那一半——听键——不能因为换了画法就丢掉。
func TestShortcutButtonBareKey(t *testing.T) {
	changed := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(30, 30)).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if ShortcutButton("Reset", "f5", ShortcutButtonOptions{}).Changed() {
				changed++
			}
		})
	}, 300, 200)
	tt.Frame()
	caps, ok := tt.Find("F5")
	if !ok {
		t.Fatalf("the bare key never showed: %v", tt.Texts())
	}
	btn := find(t, tt, "Reset")
	if caps.X < btn.X || caps.Y < btn.Y {
		t.Errorf("the badge at %v sticks out of the button at %v", caps, btn)
	}
	if dx, dy := caps.X-btn.X, caps.Y-btn.Y; dx > 6 || dy > 6 {
		t.Errorf("the badge sits %.1f, %.1f DIP inside the corner instead of on it", dx, dy)
	}
	before := baseline()
	tt.Key(0, ui.KeyF5)
	if changed != 1 || !appended(before, sound.Tap) {
		t.Errorf("the key did not fire: changed %d, cues %v", changed, sound.Recent())
	}
}

func TestSlideConfirm(t *testing.T) {
	t.Run("short drag", func(t *testing.T) {
		changed := 0
		tt := ui.NewTester(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if SlideConfirm("Slide to confirm", SlideConfirmOptions{}).Changed() {
				changed++
			}
		}, 300, 200)
		before := baseline()
		tt.Press(20, 20)
		tt.Move(60, 20)
		tt.Release(60, 20)
		tt.Advance(2 * time.Second)
		if changed != 0 || !appended(before) {
			t.Errorf("changed %d, cues %v", changed, sound.Recent())
		}
	})
	t.Run("short fling", func(t *testing.T) {
		changed := 0
		tt := ui.NewTester(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if SlideConfirm("Slide to confirm", SlideConfirmOptions{}).Changed() {
				changed++
			}
		}, 300, 200)
		before := baseline()
		tt.Press(20, 20)
		tt.Move(140, 20)
		tt.Advance(time.Millisecond)
		tt.Release(140, 20)
		tt.Advance(2 * time.Second)
		if changed != 0 || !appended(before) {
			t.Errorf("changed %d, cues %v", changed, sound.Recent())
		}
	})
	t.Run("full drag", func(t *testing.T) {
		changed := 0
		tt := ui.NewTester(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if SlideConfirm("Slide to confirm", SlideConfirmOptions{}).Changed() {
				changed++
			}
		}, 300, 200)
		before := baseline()
		tt.Press(20, 20)
		tt.Move(270, 20)
		tt.Release(270, 20)
		tt.Advance(2 * time.Second)
		if changed != 1 || !appended(before, sound.Success) {
			t.Errorf("changed %d, cues %v", changed, sound.Recent())
		}
	})
}
