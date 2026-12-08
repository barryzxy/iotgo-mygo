package form

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberRangeOptions tune a NumberRange.
type NumberRangeOptions struct {
	// From and To name the two inputs.
	From, To string
}

// NumberRange edits low and high, pushing one to keep order.
func NumberRange(label string, low, high *float64, lo, hi, step float64, o NumberRangeOptions) ui.Element {
	c := ui.Current()
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if label == "" || low == nil || high == nil || !finite(lo) || !finite(hi) || !finite(step) || lo >= hi || step <= 0 {
		panic(fmt.Sprintf("form: NumberRange %q needs values and finite lo < hi, step > 0", label))
	}
	if !(lo <= *low && *low <= *high && *high <= hi) {
		panic(fmt.Sprintf("form: NumberRange %q needs %v <= low %v <= high %v <= %v", label, lo, *low, *high, hi))
	}
	def(&o.From, "From")
	def(&o.To, "To")
	t := c.Theme()
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill)), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		FieldGroup(label, FieldGroupOptions{}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				from := ui.NumberInput(low, lo, hi, step).Label(o.From).Style(s.Grow(1))
				kit.Muted("–")
				to := ui.NumberInput(high, lo, hi, step).Label(o.To).Style(s.Grow(1))
				from.OnChange(func() {
					if *low > *high {
						*high = *low
						c.AnimationFrame()
					}
				})
				to.OnChange(func() {
					if *high < *low {
						*low = *high
						c.AnimationFrame()
					}
				})
				if from.Changed() || to.Changed() {
					sound.Play(sound.Tick)
					root.SetChanged()
					kit.Log("NumberRange", "changed")
				}
			})
		})
	})
}
