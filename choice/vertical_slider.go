package choice

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerticalSliderOptions tune a VerticalSlider.
type VerticalSliderOptions struct {
	// Height is the slider's length; 40 spacing units when zero.
	Height float32
	// Step snaps the value; free when zero.
	Step float64
}

// VerticalSlider is a slider rising from lo at the bottom.
func VerticalSlider(label string, value *float64, lo, hi float64, o VerticalSliderOptions) ui.Element {
	c := ui.Current()
	sliderArgs("VerticalSlider", label, value, lo, hi, o.Step)
	if o.Height == 0 {
		o.Height = c.Theme().Space(40)
	}
	if !(o.Height > 0) || math.IsInf(float64(o.Height), 0) {
		panic("choice: " + who("VerticalSlider", label) + " needs a positive height")
	}
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	state := ptrFloat64(value)
	s := ui.SliderBase(state, lo, reach(lo, hi, o.Step), ui.SliderOptions{Orientation: ui.Vertical, Step: o.Step}).Style(style.Height(o.Height)).Label(label)
	rail(s, func() float32 { return fraction(state.Get(), lo, hi) }, true, nil)
	released(s, state, "VerticalSlider")
	return s
}
