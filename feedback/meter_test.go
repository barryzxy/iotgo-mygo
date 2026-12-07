package feedback

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMeterColorsByThreshold(t *testing.T) {
	th := ui.LightTheme()
	sample := func(value float64, want s.Color) {
		t.Helper()
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(400)).Children(func() {
				Meter("Load", value, 0, 100, MeterOptions{Warning: 70, Critical: 90})
			})
		}, 400, 80)
		tt.Advance(2 * time.Second)
		r := find(t, tt, "Load")
		p := tt.Image().RGBAAt(int(r.X)+4, int(r.Y+r.H/2))
		if p.R != want.R || p.G != want.G || p.B != want.B {
			t.Errorf("value %v: got %v, want %v", value,
				[3]uint8{p.R, p.G, p.B}, [3]uint8{want.R, want.G, want.B})
		}
	}
	sample(30, th.Success)
	sample(80, th.Warning)
	sample(95, th.Danger)
}

func TestMeterPanics(t *testing.T) {
	panics(t, "Meter empty label", func() {
		tt := ui.NewTester(func() { Meter("", 1, 0, 2, MeterOptions{}) }, 200, 40)
		tt.Frame()
	})
	panics(t, "Meter lo >= hi", func() {
		tt := ui.NewTester(func() { Meter("x", 1, 2, 1, MeterOptions{}) }, 200, 40)
		tt.Frame()
	})
}
