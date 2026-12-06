package choice

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSliderDelegatesToValueSlider(t *testing.T) {
	v := 20.0
	var r ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(40).Children(func() {
			r = Slider(c, "Volume", &v, 0, 100, SliderOptions{}).Width(220).LayoutBounds()
		})
	}, 320, 140)
	tt.Frame()
	y := r.Y + r.H/2
	tt.Press(r.X+r.W*0.2, y)
	tt.Move(r.X+r.W*0.8, y)
	if v < 70 || v > 90 {
		t.Fatalf("value %v after drag", v)
	}
	tt.Release(r.X+r.W*0.8, y)
	settles(t, tt, "Slider bubble")
}
