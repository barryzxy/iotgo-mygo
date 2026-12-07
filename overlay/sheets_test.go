package overlay

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestDrawer(t *testing.T) {
	open, changed := false, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		Drawer("Filters", &open, DrawerOptions{}, func() { ui.Text("Price") }).OnChange(func() { changed++ })
	}, 800, 500)
	before := baseline()
	open = true
	tt.Frame()
	if !tt.HasText("Price") || !tt.FrameRequested() {
		t.Fatalf("did not slide in: %q", tt.Texts())
	}
	settles(t, tt, "Drawer")
	if r := find(t, tt, "Filters"); r.X < 400 {
		t.Errorf("not at the end: %+v", r)
	}
	tt.ClickAt(ui.Point{X: 40, Y: 250})
	tt.Frame()
	if open || changed != 1 {
		t.Fatalf("outside click: open %v, changed %d", open, changed)
	}
	cues(t, before, sound.Open, sound.Close)

	open = true
	tr := ui.NewTester(func() { Drawer("Filters", &open, DrawerOptions{}, func() { ui.Text("Price") }) }, 800, 500)
	tr.SetDirection(ui.RightToLeft)
	settles(t, tr, "right to left")
	if r := find(t, tr, "Filters"); r.X > 400 {
		t.Errorf("right to left: not at the start: %+v", r)
	}
}

func TestBottomSheet(t *testing.T) {
	open, snap, changed := true, 0, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		BottomSheet("Details", &open, &snap, BottomSheetOptions{}, func() { ui.Text("Notes") }).OnChange(func() { changed++ })
	}, 600, 700)
	settles(t, tt, "BottomSheet")
	low := find(t, tt, "Notes").Y
	before := baseline()
	tt.Key(0, ui.KeyUp)
	settles(t, tt, "Up")
	if snap != 1 || find(t, tt, "Notes").Y >= low {
		t.Fatalf("Up: snap %d, notes at %v (was %v)", snap, find(t, tt, "Notes").Y, low)
	}
	r := find(t, tt, "Details")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2 + float32(i)*15})
	}
	tt.Advance(300 * time.Millisecond)
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2 + 120})
	settles(t, tt, "dragged down")
	if snap != 0 || !open {
		t.Fatalf("drag: snap %d, open %v", snap, open)
	}
	r = find(t, tt, "Details")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2 + float32(i)*40})
	}
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2 + 320})
	settles(t, tt, "dragged away")
	if open || changed != 3 {
		t.Errorf("close: open %v, changed %d", open, changed)
	}
	cues(t, before, sound.Swipe, sound.Swipe, sound.Swipe)
	panics(t, "falling heights", func() {
		render(func() {
			o, s := true, 0
			BottomSheet("x", &o, &s, BottomSheetOptions{Heights: []float32{300, 100}}, func() {})
		})
	})
}

func TestTopSheet(t *testing.T) {
	open := false
	tt := ui.NewTester(func() { TopSheet("Search", &open, TopSheetOptions{}, func() { ui.Text("Query") }) }, 600, 500)
	before := baseline()
	open = true
	tt.Frame()
	if !tt.HasText("Query") || !tt.FrameRequested() {
		t.Fatalf("did not drop: %q", tt.Texts())
	}
	settles(t, tt, "TopSheet")
	if r := find(t, tt, "Search"); r.Y > 100 {
		t.Errorf("not at the top: %+v", r)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open {
		t.Error("Escape did not close")
	}
	cues(t, before, sound.Open)
}

func TestInspector(t *testing.T) {
	open, changed := false, 0
	props := []Prop{{"Width", "320"}, {"Height", "240"}}
	tt := ui.NewTester(func() {
		ui.Text("Canvas")
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		Inspector("Layer", props, &open, InspectorOptions{}).OnChange(func() { changed++ })
	}, 800, 500)
	before := baseline()
	open = true
	tt.Frame()
	if !tt.HasText("240") || !tt.FrameRequested() {
		t.Fatalf("did not slide in: %q", tt.Texts())
	}
	settles(t, tt, "Inspector")
	if r := find(t, tt, "Layer"); r.X < 400 {
		t.Errorf("not on the right: %+v", r)
	}
	click(t, tt, "Close")
	if open || changed != 1 {
		t.Errorf("close: open %v, changed %d", open, changed)
	}
	cues(t, before, sound.Open)
	panics(t, "nameless prop", func() {
		render(func() { o := true; Inspector("x", []Prop{{"", "1"}}, &o, InspectorOptions{}) })
	})
}
