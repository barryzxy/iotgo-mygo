package input

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFieldOptions tune a NumberField.
type NumberFieldOptions struct {
	// Min, Max and Step bound keyboard changes.
	Min, Max, Step float64
}

// NumberField has arrows, keys and rolling digits.
func NumberField(label string, value *float64, o NumberFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || !finite(*value) {
		panic("input: NumberField needs a finite value")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	if o.Max == 0 {
		o.Max = 100
	}
	if !finite(o.Min) || !finite(o.Max) || !finite(o.Step) || o.Step <= 0 || o.Min > o.Max {
		panic("input: NumberField needs a valid range and step")
	}
	t := c.Theme()
	root := numberBase().Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.AlignSelf(s.Start))
	root.Children(func() {
		num := ptrFloat64(value)
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		decrease := ui.ButtonBase()
		decrease.Label("Decrease " + label)
		decrease.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(decrease).Children(func() { ui.Text("−") })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// The read-out follows the value, which an arrow moves: made in the view
		// body it would keep the number the field opened with.
		ui.Dynamic(func() {
			kit.Numeric(i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), num.Get(), i18n.NumberOptions{MaxFractionDigits: stepDigits(o.Step)})).Style(s.Padding(t.Space(1), t.Space(2)))
		})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		increase := ui.ButtonBase()
		increase.Label("Increase " + label)
		increase.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(increase).Children(func() { ui.Text("+") })
		wireStepper(root, decrease, increase, func(dir float64) {
			next := min(o.Max, max(o.Min, num.Peek()+dir*o.Step))
			if next == num.Peek() {
				return
			}
			num.Set(next)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("NumberField", "changed", "value", next)
		})
	})
	return root
}

// stepDigits returns the decimals needed to show a step.
func stepDigits(step float64) int {
	text := strconv.FormatFloat(step, 'f', -1, 64)
	_, fraction, found := strings.Cut(text, ".")
	if !found {
		return 0
	}
	return len(strings.TrimRight(fraction, "0"))
}
