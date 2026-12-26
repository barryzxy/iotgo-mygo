package button

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBinaryIconButtons(t *testing.T) {
	cases := []struct {
		name  string
		label string
		loops bool
		build func(*bool) ui.Element
	}{
		{"ThemeToggle", "Toggle theme", false, func(on *bool) ui.Element { return ThemeToggle(on, ThemeToggleOptions{}) }},
		{"VoiceButton", "Voice", true, func(on *bool) ui.Element { return VoiceButton(on, VoiceButtonOptions{}) }},
		{"PlayButton", "Play", false, func(on *bool) ui.Element { return PlayButton(on, PlayButtonOptions{}) }},
		{"ExpandButton", "Expand", false, func(on *bool) ui.Element { return ExpandButton(on, ExpandButtonOptions{}) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			on := false
			tt := uitest.Open(t, func() {
				tc.build(&on)
			}, 300, 200)
			before := baseline()
			if err := tt.Click(tc.label); err != nil {
				t.Fatal(err)
			}
			if !on || !appended(before, sound.Toggle) {
				t.Errorf("on %v", on)
			}
			if tc.loops {
				if !tt.FrameRequested() {
					t.Error("active rings did not loop")
				}
			} else {
				settles(t, tt, tc.name)
			}
			if err := tt.Click(tc.label); err != nil {
				t.Fatal(err)
			}
			settles(t, tt, tc.name+" off")
			if on {
				t.Errorf("off %v", on)
			}
		})
	}
}

// 宿主自己开始播放（比如从通知里点了一手）：按钮得按下去、图标得换成暂停。
func TestPlayButtonFollowsHost(t *testing.T) {
	playing := false
	tt := uitest.Open(t, func() {
		PlayButton(&playing, PlayButtonOptions{})
	}, 300, 200)
	hostTick(tt)
	if tt.Checked("Play") {
		t.Fatalf("起手就按着: %v", playing)
	}
	playing = true
	hostTick(tt)
	if !tt.Checked("Play") {
		t.Errorf("宿主写 playing=true 后 Checked %v", tt.Checked("Play"))
	}
	quiet(t, tt)
}

// 宿主自己撑开了面板：Expanded 得跟着置上，不能还停在装配那一刻。
func TestExpandButtonFollowsHost(t *testing.T) {
	expanded := false
	tt := uitest.Open(t, func() {
		ExpandButton(&expanded, ExpandButtonOptions{})
	}, 300, 200)
	hostTick(tt)
	if info, ok := tt.AccessNamed("Expand"); ok && info.Expanded {
		t.Fatalf("起手就开着: %v", expanded)
	}
	expanded = true
	hostTick(tt)
	info, ok := tt.AccessNamed("Expand")
	if !ok || !info.Expanded {
		t.Errorf("宿主写 expanded=true 后 ok=%v expanded=%v", ok, info.Expanded)
	}
	quiet(t, tt)
}

func TestSortButton(t *testing.T) {
	direction := SortNone
	tt := uitest.Open(t, func() {
		SortButton("Sort", &direction)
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
	if !appended(before, sound.Tick, sound.Tick, sound.Tick) {
		t.Errorf("cues %v", sound.Recent())
	}
	panics(t, "SortButton direction", func() {
		ui.Render(func() { d := SortDirection(9); SortButton("Sort", &d) }, 10, 10, 1)
	})
	quiet(t, tt)
}

func TestRefreshButton(t *testing.T) {
	refreshing := ui.NewSignal(false)
	clicks := 0
	tt := uitest.Open(t, func() {
		kit.Click(RefreshButton("Refresh", refreshing), sound.Tap, func() {
			clicks++
			refreshing.Set(true)
		})
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 || !refreshing.Get() || !appended(before, sound.Tap) || !tt.FrameRequested() {
		t.Error("refresh did not start its loop")
	}
	refreshing.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("refresh loop did not stop")
	}
	quiet(t, tt)
}

func TestShortcutButton(t *testing.T) {
	tt := uitest.Open(t, func() {
		ShortcutButton("Command", "mod+k", ShortcutButtonOptions{})
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Command"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyK)
	if !appended(before, sound.Tap, sound.Tap) {
		t.Errorf("cues %v", sound.Recent())
	}
	panics(t, "ShortcutButton keys", func() {
		ui.Render(func() { ShortcutButton("Command", "", ShortcutButtonOptions{}) }, 10, 10, 1)
	})
	quiet(t, tt)
}

func TestSlideConfirmCatchSpring(t *testing.T) {
	var accent s.Color
	tt := uitest.Open(t, func() {
		accent = s.Palette.Accent
		SlideConfirm("Slide to confirm", SlideConfirmOptions{})
	}, 300, 200)
	pressXY(tt, 20, 20)
	moveXY(tt, 60, 20)
	releaseXY(tt, 60, 20)
	tt.Advance(50 * time.Millisecond)
	position := func(y int) int {
		for x := 0; x < 300; x++ {
			if near(tt.Image(), x, y, accent) {
				return x
			}
		}
		return -1
	}
	row, ok := tt.Find("Slide to confirm")
	if !ok {
		t.Fatal("slide track missing")
	}
	cy := row.Y + row.H/2
	thumbY := int(cy)
	before := position(thumbY)
	if before < 0 {
		t.Fatal("thumb was not visible")
	}
	pressXY(tt, float32(before), cy)
	moveXY(tt, float32(before+5), cy)
	if after := position(thumbY); after < before-1 {
		t.Fatalf("thumb jumped from %d to %d", before, after)
	}
	releaseXY(tt, float32(before+5), cy)
	tt.Frame()
	cues := baseline()
	pressXY(tt, row.X+8, cy)
	moveXY(tt, 270, cy)
	releaseXY(tt, 270, cy)
	tt.Advance(2 * time.Second)
	if !appended(cues, sound.Success) {
		t.Error("caught drag did not confirm")
	}
	quiet(t, tt)
}

func TestShortcutButtonNested(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			ShortcutButton("Command", "mod+k", ShortcutButtonOptions{})
			ui.Button("Focus").AutoFocus()
		})
	}, 300, 200)
	before := baseline()
	tt.Key(ui.Cmd, ui.KeyK)
	if !appended(before, sound.Tap) {
		t.Errorf("cues %v", sound.Recent())
	}
	quiet(t, tt)
}

func TestShortcutButtonDisabled(t *testing.T) {
	tt := uitest.Open(t, func() {
		ShortcutButton("Command", "mod+k", ShortcutButtonOptions{Disabled: true})
	}, 300, 200)
	before := baseline()
	tt.Key(ui.Cmd, ui.KeyK)
	if !appended(before) {
		t.Errorf("cues %v", sound.Recent())
	}
	quiet(t, tt)
}

func TestShortcutButtonBareKey(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(30, 30)).Children(func() {
			ShortcutButton("Reset", "f5", ShortcutButtonOptions{})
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
	if !appended(before, sound.Tap) {
		t.Errorf("the key did not fire: cues %v", sound.Recent())
	}
	quiet(t, tt)
}

func TestSlideConfirm(t *testing.T) {
	t.Run("short drag", func(t *testing.T) {
		tt := uitest.Open(t, func() {
			SlideConfirm("Slide to confirm", SlideConfirmOptions{})
		}, 300, 200)
		before := baseline()
		pressXY(tt, 20, 20)
		moveXY(tt, 60, 20)
		releaseXY(tt, 60, 20)
		tt.Advance(2 * time.Second)
		if !appended(before) {
			t.Errorf("cues %v", sound.Recent())
		}
	})
	t.Run("short fling", func(t *testing.T) {
		tt := uitest.Open(t, func() {
			SlideConfirm("Slide to confirm", SlideConfirmOptions{})
		}, 300, 200)
		before := baseline()
		pressXY(tt, 20, 20)
		moveXY(tt, 140, 20)
		tt.Advance(time.Millisecond)
		releaseXY(tt, 140, 20)
		tt.Advance(2 * time.Second)
		if !appended(before) {
			t.Errorf("cues %v", sound.Recent())
		}
	})
	t.Run("full drag", func(t *testing.T) {
		tt := uitest.Open(t, func() {
			SlideConfirm("Slide to confirm", SlideConfirmOptions{})
		}, 300, 200)
		before := baseline()
		pressXY(tt, 20, 20)
		moveXY(tt, 270, 20)
		releaseXY(tt, 270, 20)
		tt.Advance(2 * time.Second)
		if !appended(before, sound.Success) {
			t.Errorf("cues %v", sound.Recent())
		}
	})
}
