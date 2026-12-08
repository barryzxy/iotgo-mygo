package overlay

import (
	"fmt"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// lit reports whether label's center shows the page background.
func lit(t *testing.T, tt *ui.Tester, label string) bool {
	t.Helper()
	r, bg := find(t, tt, label), ui.LightTheme().Background
	p := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
	return p.R == bg.R && p.G == bg.G && p.B == bg.B
}

func TestTour(t *testing.T) {
	step, open, changed := 0, true, 0
	steps := []TourStep{{"Name it", "Type a name."}, {"Save it", "Keep your work."}}
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(40), style.Gap(200)).Children(func() {
			a := ui.ButtonBase().Label("Name field").Style(style.Width(120), style.Height(32))
			b := ui.ButtonBase().Label("Save button").Style(style.Width(120), style.Height(32))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			Tour("Intro", []ui.Element{a, b}, steps, &step, &open, TourOptions{}).OnChange(func() { changed++ })
		})
	}, 600, 600)
	settles(t, tt, "Tour")
	if !lit(t, tt, "Name field") || lit(t, tt, "Save button") {
		t.Fatalf("step 1: the hole is not on the first anchor")
	}
	before := baseline()
	click(t, tt, "Next")
	if step != 1 || !tt.FrameRequested() {
		t.Fatalf("next: step %d, moving %v", step, tt.FrameRequested())
	}
	settles(t, tt, "next")
	if lit(t, tt, "Name field") || !lit(t, tt, "Save button") {
		t.Errorf("step 2: the hole did not move to the second anchor")
	}
	click(t, tt, "Done")
	if open || changed != 2 {
		t.Errorf("done: open %v, changed %d", open, changed)
	}
	cues(t, before, sound.Tick, sound.Tick)
	panics(t, "anchor per step", func() {
		render(func() { s, o := 0, true; Tour("x", nil, steps, &s, &o, TourOptions{}) })
	})
}

func TestPreviewPane(t *testing.T) {
	key := -1
	tt := ui.NewTester(func() {
		PreviewPane("Preview", &key, PreviewPaneOptions{}, func() { ui.Text(fmt.Sprint("Item ", key)) })
	}, 400, 300)
	if !tt.HasText("Select an item to preview") {
		t.Fatalf("empty %q", tt.Texts())
	}
	key = 1
	tt.Frame()
	settles(t, tt, "first item")
	key = 2
	tt.Frame()
	// Texts leaves out the page fading away.
	if !tt.HasText("Item 2") || !tt.FrameRequested() {
		t.Fatalf("no cross-fade: %q", tt.Texts())
	}
	settles(t, tt, "cross-fade")
	if tt.HasText("Item 1") {
		t.Errorf("old item stayed: %q", tt.Texts())
	}
	panics(t, "bad key", func() { render(func() { k := -2; PreviewPane("x", &k, PreviewPaneOptions{}, func() {}) }) })
}
