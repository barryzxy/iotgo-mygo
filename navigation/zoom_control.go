package navigation

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZoomControlOptions tune a ZoomControl; zero values take defaults.
type ZoomControlOptions struct {
	Min, Max, Step, FitTo float64
	Out, In, Fit          string
}

// ZoomControl is minus, a rolling percent, plus and fit.
func ZoomControl(label string, zoom *float64, o ZoomControlOptions) ui.Element {
	c := ui.Current()
	if o.Min == 0 {
		o.Min = 0.25
	}
	if o.Max == 0 {
		o.Max = 4
	}
	if o.Step == 0 {
		o.Step = 0.25
	}
	if o.FitTo == 0 {
		o.FitTo = 1
	}
	for _, v := range []float64{o.Min, o.Max, o.Step, o.FitTo} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(fmt.Sprintf("navigation: ZoomControl %q options must be finite", label))
		}
	}
	if label == "" || zoom == nil || o.Min <= 0 || o.Min >= o.Max || o.Step <= 0 || o.FitTo < o.Min || o.FitTo > o.Max ||
		math.IsNaN(*zoom) || *zoom < o.Min || *zoom > o.Max {
		panic(fmt.Sprintf("navigation: ZoomControl %q needs a zoom inside a valid range", label))
	}
	def(&o.Out, "Zoom out")
	def(&o.In, "Zoom in")
	def(&o.Fit, "Fit")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Padding(t.Space(0.5)), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).FocusGroup(ui.Horizontal).Label(label)
	zs := ptrFloat(zoom)
	set := func(v float64) {
		zs.Set(v)
		kit.Log("ZoomControl", "zoomed", "percent", math.Round(v*100))
	}
	return root.Children(func() {
		arrowButton(o.Out, "minus", func() bool { return zs.Peek() <= o.Min }, sound.Tick, func() {
			set(max(o.Min, math.Round((zs.Peek()-o.Step)/o.Step)*o.Step))
		})
		ui.Row().Style(s.Width(t.Space(14)), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			motion.RollingDigits(func() int64 { return int64(math.Round(zs.Get() * 100)) }).Style(s.FontSize(t.Rem(0.9)))
			ui.Text("%")
		})
		arrowButton(o.In, "plus", func() bool { return zs.Peek() >= o.Max }, sound.Tick, func() {
			set(min(o.Max, math.Round((zs.Peek()+o.Step)/o.Step)*o.Step))
		})
		arrowButton(o.Fit, "scan", func() bool { return zs.Peek() == o.FitTo }, sound.Tick, func() {
			set(o.FitTo)
		})
	})
}
