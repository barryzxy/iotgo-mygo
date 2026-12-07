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
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill)), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		FieldGroup(label, FieldGroupOptions{}, func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				from := ui.NumberInput(low, lo, hi, step).Label(o.From).Style(s.Grow(1))
				kit.Muted("–")
				to := ui.NumberInput(high, lo, hi, step).Label(o.To).Style(s.Grow(1))
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				from.OnChange(func() {
					if *low > *high {
						*high = *low
						// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
						c.AnimationFrame()
					}
				})
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				to.OnChange(func() {
					if *high < *low {
						*low = *high
						c.AnimationFrame()
					}
				})
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if from.Changed() || to.Changed() {
					sound.Play(sound.Tick)
					root.SetChanged()
					kit.Log("NumberRange", "changed")
				}
			})
		})
	})
}
