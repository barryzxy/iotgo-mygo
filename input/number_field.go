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
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		decrease := ui.ButtonBase().Label("Decrease "+label).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(decrease).Children(func() { ui.Text("−") })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), *value, i18n.NumberOptions{MaxFractionDigits: stepDigits(o.Step)})).Style(s.Padding(t.Space(1), t.Space(2)))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		increase := ui.ButtonBase().Label("Increase "+label).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(increase).Children(func() { ui.Text("+") })
		step := 0.0
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		if decrease.Clicked() || root.Shortcut(0, ui.KeyDown) {
			step = -o.Step
		} else if increase.Clicked() || root.Shortcut(0, ui.KeyUp) {
			step = o.Step
		}
		if step != 0 {
			next := min(o.Max, max(o.Min, *value+step))
			if next != *value {
				*value = next
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("NumberField", "changed", "value", *value)
			}
		}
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
