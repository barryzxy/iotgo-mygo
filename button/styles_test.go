package button

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestTextStyles(t *testing.T) {
	cases := []struct {
		name  string
		cue   sound.Cue
		build func(string) ui.Element
	}{
		{"Solid", sound.Tap, Solid},
		{"Soft", sound.Tap, Soft},
		{"Outline", sound.Tap, Outline},
		{"Ghost", sound.Tap, Ghost},
		{"Destructive", sound.Delete, Destructive},
		{"Pill", sound.Tap, Pill},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clicks := 0
			tt := ui.NewTester(func() {
				kit.Click(tc.build("Continue"), tc.cue, func() {
					clicks++
				})
			}, 300, 200)
			r := find(t, tt, "Continue")
			moveXY(tt, r.X+r.W/2, r.Y+r.H/2)
			settles(t, tt, tc.name+" hover")
			before := baseline()
			if err := tt.Click("Continue"); err != nil {
				t.Fatal(err)
			}
			if clicks != 1 || !appended(before, tc.cue) {
				t.Errorf("clicks %d, cues %v", clicks, sound.Recent())
			}
		})
	}
}

func TestIconButtons(t *testing.T) {
	cases := []struct {
		name  string
		build func(string) ui.Element
	}{
		{"IconButton", func(label string) ui.Element {
			return IconButton(label, "pencil", IconButtonOptions{})
		}},
		{"IconLabel", func(label string) ui.Element { return IconLabel(label, "pencil") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() { tc.build("Edit") }, 300, 200)
			r := find(t, tt, "Edit")
			moveXY(tt, r.X+r.W/2, r.Y+r.H/2)
			settles(t, tt, tc.name)
			taps := baseline()
			if err := tt.Click("Edit"); err != nil {
				t.Fatal(err)
			}
			if !appended(taps, sound.Tap) {
				t.Error("missing tap cue")
			}
		})
	}
	panics(t, "IconButton label", func() { ui.Render(func() { IconButton("", "pencil", IconButtonOptions{}) }, 10, 10, 1) })
}

func TestFab(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): this handler changes clicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		kit.Click(Fab("Add", "plus"), sound.Pop, func() {
			clicks++
		})
	}, 300, 200)
	settles(t, tt, "Fab arrival")
	pops := baseline()
	if err := tt.Click("Add"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 || !appended(pops, sound.Pop) {
		t.Errorf("clicks %d, cues %v", clicks, sound.Recent())
	}
	quiet(t, tt)
}
