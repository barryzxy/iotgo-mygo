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
	t := ui.Untrack(c.Theme)
	lowSig, highSig := ptrFloat(low), ptrFloat(high)
	// The two keep their order: a value that passes the other pushes it along,
	// which the handler does on the signal the other input reads, so the push
	// shows in the field at once.
	push := func(lowChanged bool) {
		switch {
		case lowChanged && lowSig.Peek() > highSig.Peek():
			highSig.Set(lowSig.Peek())
		case !lowChanged && highSig.Peek() < lowSig.Peek():
			lowSig.Set(highSig.Peek())
		}
		sound.Play(sound.Tick)
		kit.Log("NumberRange", "changed")
	}
	root := kit.Arrive(ui.Column().Style(s.Width(s.Fill)), s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		FieldGroup(label, FieldGroupOptions{}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.NumberInput(lowSig, lo, hi, step).Label(o.From).Style(s.Grow(1)).OnChange(func() { push(true) })
				kit.Muted("–")
				ui.NumberInput(highSig, lo, hi, step).Label(o.To).Style(s.Grow(1)).OnChange(func() { push(false) })
			})
		})
	})
}
