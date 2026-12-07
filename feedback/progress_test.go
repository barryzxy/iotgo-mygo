package feedback

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestProgressBar(t *testing.T) {
	v := ui.NewSignal(0.25)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(400)).Children(func() { Progress("Upload", v.Get) })
	}, 400, 100)
	v.Set(0.75)
	tt.Frame()
	settles(t, tt, "Progress fill")
	th := ui.LightTheme()
	img := tt.Image()
	at := func(x int) bool {
		p := img.RGBAAt(x, 3)
		return p.R == th.Accent.R && p.G == th.Accent.G && p.B == th.Accent.B
	}
	if !at(290) || at(310) {
		t.Errorf("fill does not end at 75%%: 290=%v 310=%v", at(290), at(310))
	}
	for _, bad := range []float64{-0.1, 1.5, math.NaN()} {
		panics(t, "bad value", func() { render(func() { Progress("x", func() float64 { return bad }) }) })
	}
}

func TestStripedAndSegments(t *testing.T) {
	done := 1
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Gap(8)).Children(func() {
			StripedProgress("Sync", func() float64 { return 0.5 })
			SegmentProgress("Steps", 4, func() int { return done })
		})
	}, 400, 100)
	loops(t, tt, "stripes")
	panics(t, "done past n", func() { render(func() { SegmentProgress("x", 3, func() int { return 4 }) }) })
}

func TestSegmentProgressStaggers(t *testing.T) {
	done := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(400)).Children(func() { SegmentProgress("Steps", 4, done.Get) })
	}, 400, 40)
	done.Set(4)
	tt.Frame()
	settles(t, tt, "segments")
	tt.Advance(time.Second)
	th := ui.LightTheme()
	p := tt.Image().RGBAAt(390, 3)
	if p.R != th.Accent.R || p.B != th.Accent.B {
		t.Errorf("last segment not filled: %v", p)
	}
}

func TestGaugeNeedleAngles(t *testing.T) {
	tt := ui.NewTester(func() { Gauge("Speed", func() float64 { return 25 }, 0, 100, GaugeOptions{}) }, 300, 200)
	tt.Advance(2 * time.Second)
	r, th := find(t, tt, "Speed"), ui.LightTheme()
	cx, cy := r.X+r.W/2, r.Y+th.Space(19)-th.Space(1.5)
	p := tt.Image().RGBAAt(int(cx-23), int(cy-23))
	if int(p.R)+int(p.G)+int(p.B) > 3*128 {
		t.Errorf("no needle up-left of the center at 25%%: %v", p)
	}
}

func TestRingAndGauge(t *testing.T) {
	v := ui.NewSignal(0.4)
	tt := ui.NewTester(func() {
		ui.Row().Style(style.Gap(8)).Children(func() {
			ProgressRing("Done", v.Get, ProgressRingOptions{})
			Gauge("Speed", func() float64 { return v.Get() * 100 }, 0, 100, GaugeOptions{Format: "%.0f km/h"})
		})
	}, 400, 200)
	find(t, tt, "40%")
	find(t, tt, "40 km/h")
	v.Set(0.9)
	tt.Frame()
	settles(t, tt, "ring and needle")
	find(t, tt, "90%")
	panics(t, "gauge out of range", func() {
		render(func() { Gauge("x", func() float64 { return 120 }, 0, 100, GaugeOptions{}) })
	})
	panics(t, "gauge infinite", func() {
		render(func() { Gauge("x", func() float64 { return 0 }, math.Inf(-1), 1, GaugeOptions{}) })
	})
}

func TestLoaders(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Style(style.Gap(8)).Children(func() {
			IndeterminateBar("Connecting").Style(style.Width(80))
			Spinner("Small", SpinnerOptions{Size: SpinSmall})
			Spinner("Large", SpinnerOptions{Size: SpinLarge})
			DotsLoader("Dots")
			PulseLoader("Pulse")
			BarsLoader("Bars")
			OrbitLoader("Orbit")
		})
	}, 600, 100)
	for _, s := range []string{"Connecting", "Small", "Large", "Dots", "Pulse", "Bars", "Orbit"} {
		find(t, tt, s)
	}
	a := tt.Image()
	before := append(a.Pix[:0:0], a.Pix...)
	tt.Advance(170 * time.Millisecond)
	if string(before) == string(tt.Image().Pix) {
		t.Error("loaders drew the same frame twice")
	}
	loops(t, tt, "loaders")
	if s, ok := tt.Find("Large"); !ok || s.W != ui.LightTheme().Space(10) {
		t.Errorf("large spin %v", s)
	}
	panics(t, "unknown size", func() { render(func() { Spinner("x", SpinnerOptions{Size: 7}) }) })
	panics(t, "no label", func() { render(func() { DotsLoader("") }) })
}

func TestSkeletons(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Gap(8), style.Width(320)).Children(func() {
			Skeleton()
			SkeletonText(3)
			SkeletonCard()
			SkeletonList(2)
		})
	}, 400, 700)
	moved := false
	for range 20 {
		a := tt.Image()
		before := append(a.Pix[:0:0], a.Pix...)
		tt.Advance(100 * time.Millisecond)
		moved = moved || string(before) != string(tt.Image().Pix)
	}
	if !moved {
		t.Error("sheen did not move over two seconds")
	}
	loops(t, tt, "skeletons")
	panics(t, "no lines", func() { render(func() { SkeletonText(0) }) })
	panics(t, "no rows", func() { render(func() { SkeletonList(0) }) })
}
