package choice

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSliderDelegatesToValueSlider(t *testing.T) {
	v := 20.0
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(40)).Children(func() {
			Slider("Volume", &v, 0, 100, SliderOptions{}).Style(s.Width(220))
		})
	}, 320, 140)
	tt.Frame()
	r := find(t, tt, "Volume")
	y := r.Y + r.H/2
	pressAt(tt, r.X+r.W*0.2, y)
	moveAt(tt, r.X+r.W*0.8, y)
	if v < 70 || v > 90 {
		t.Fatalf("value %v after drag", v)
	}
	releaseAt(tt, r.X+r.W*0.8, y)
	settles(t, tt, "Slider bubble")
	quiet(t, tt)
}
