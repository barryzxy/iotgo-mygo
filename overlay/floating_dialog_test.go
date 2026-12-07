package overlay

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestFloatingDialogDrag(t *testing.T) {
	open, at, changed := true, ui.Point{X: 40, Y: 40}, 0
	tt := ui.NewTester(func(c *ui.Context) {
		if FloatingDialog(c, "Match", &open, &at, FloatingDialogOptions{Width: 200, MaxHeight: 240}, func() {
			ui.Text(c, "Body")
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
