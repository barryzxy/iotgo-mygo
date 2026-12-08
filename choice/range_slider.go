package choice

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RangeSliderOptions tune a RangeSlider.
type RangeSliderOptions struct {
	// Format writes both values; "%.0f" when empty.
	Format string
}

// RangeSlider is two knobs with rolling values above.
func RangeSlider(label string, low, high *float64, lo, hi, step float64, o RangeSliderOptions) ui.Element {
	c := ui.Current()
	if low == nil || high == nil || !(step > 0) {
		panic("choice: " + who("RangeSlider", label) + " needs both values and a step")
	}
	sliderArgs("RangeSlider", label, low, lo, hi, step)
	sliderArgs("RangeSlider", label, high, lo, hi, step)
	if *low > *high || !onStep(*low, lo, step) || !onStep(*high, lo, step) {
		panic("choice: " + who("RangeSlider", label) + " needs low <= high, both on the step")
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	loSig, hiSig := ptrFloat64(low), ptrFloat64(high)
	return root.Children(func() {
		ui.Row().Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, loSig.Get()) }).Style(s.TextColor(s.Palette.TextMuted), ui.Animate(&ui.Transition{Animation: quick}))
			ui.Spacer()
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, hiSig.Get()) }).Style(s.TextColor(s.Palette.TextMuted), ui.Animate(&ui.Transition{Animation: quick}))
		})
		kit.Change(ui.RangeSlider(loSig, hiSig, lo, reach(lo, hi, step), step).Label(label).Style(s.Width(s.Fill)), sound.Tick, func() {
			root.SetChanged()
			kit.Log("RangeSlider", "changed", "low", *low, "high", *high)
		})
	})
}
