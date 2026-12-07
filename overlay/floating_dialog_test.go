package overlay

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestFloatingDialogDrag(t *testing.T) {
	open, at, changed := true, ui.Point{X: 40, Y: 40}, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if FloatingDialog("Match", &open, &at, FloatingDialogOptions{Width: 200, MaxHeight: 240}, func() {
			ui.Text("Body")
		}).Changed() {
			changed++
		}
	}, 800, 600)
	settles(t, tt, "dialog")
	r := find(t, tt, "Body")
	before := baseline()
	pull(tt, r.X-20, r.Y-20, 120, 80, 10)
	settles(t, tt, "moved")
	if at.X <= 40 && at.Y <= 40 {
		t.Fatalf("drag did not move panel: at %+v", at)
	}
	cues(t, before, sound.Drop)
}
