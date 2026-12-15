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

// ZoomControlOptions 调整 ZoomControl；零值取默认。
type ZoomControlOptions struct {
	Min, Max, Step, FitTo float64
	Out, In, Fit          string
}

// ZoomControl 是减号、一个滚动的百分比、加号与适配。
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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Padding(t.Space(0.5)), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).FocusGroup(ui.Horizontal).Label(label)
	zs := ptrFloat(zoom)
	set := func(v float64) {
		zs.Set(v)
		kit.Log("ZoomControl", "zoomed", "percent", math.Round(v*100))
	}
	return root.Children(func() {
		// 两颗箭头的禁用态绑定读 Get：Disabled 是经由这个函数订阅的，
		// 里面换成 Peek 就会把禁用模样冻结在装配那一刻。
		arrowButton(o.Out, "minus", func() bool { return zs.Get() <= o.Min }, sound.Tick, func() {
			set(max(o.Min, math.Round((zs.Peek()-o.Step)/o.Step)*o.Step))
		})
		ui.Row().Style(s.Width(t.Space(14)), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			motion.RollingDigits(func() int64 { return int64(math.Round(zs.Get() * 100)) }).Style(s.FontSize(t.Rem(0.9)))
			ui.Text("%")
		})
		arrowButton(o.In, "plus", func() bool { return zs.Get() >= o.Max }, sound.Tick, func() {
			set(min(o.Max, math.Round((zs.Peek()+o.Step)/o.Step)*o.Step))
		})
		arrowButton(o.Fit, "scan", func() bool { return zs.Get() == o.FitTo }, sound.Tick, func() {
			set(o.FitTo)
		})
	})
}
