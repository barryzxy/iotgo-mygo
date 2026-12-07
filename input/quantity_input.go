package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuantityInputOptions tune a QuantityInput.
type QuantityInputOptions struct {
	// Min and Max bound the quantity.
	Min, Max int
}

// QuantityInput is minus, a rolling value and plus.
func QuantityInput(label string, value *int, o QuantityInputOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: QuantityInput needs a value")
	}
	if o.Max == 0 {
		o.Max = 99
	}
	if o.Min > o.Max || *value < o.Min || *value > o.Max {
		panic("input: QuantityInput needs a valid range")
	}
	t := c.Theme()
	root := numberBase().Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.AlignSelf(s.Start))
	return root.Children(func() {
		num := ptrInt(value)
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		decrease := ui.ButtonBase()
		decrease.Label("Decrease " + label)
		decrease.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(decrease).Children(func() { ui.Text("−") })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Dynamic(func() {
			kit.Numeric(strconv.Itoa(num.Get())).Style(s.Padding(t.Space(1), t.Space(2)))
		})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		increase := ui.ButtonBase()
		increase.Label("Increase " + label)
		increase.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(increase).Children(func() { ui.Text("+") })
		wireStepper(root, decrease, increase, func(dir int) {
			next := num.Peek() + dir
			if next < o.Min || next > o.Max {
				return
			}
			num.Set(next)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("QuantityInput", "changed", "value", next)
		})
	})
}
