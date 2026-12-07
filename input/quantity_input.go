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
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		decrease := ui.ButtonBase().Label("Decrease "+label).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(decrease).Children(func() { ui.Text("−") })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(strconv.Itoa(*value)).Style(s.Padding(t.Space(1), t.Space(2)))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		increase := ui.ButtonBase().Label("Increase "+label).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(increase).Children(func() { ui.Text("+") })
		step := 0
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		if decrease.Clicked() || root.Shortcut(0, ui.KeyDown) {
			step = -1
		} else if increase.Clicked() || root.Shortcut(0, ui.KeyUp) {
			step = 1
		}
		if step != 0 {
			if step > 0 && *value == o.Max || step < 0 && *value == o.Min {
				return
			}
			next := *value + step
			if next != *value {
				*value = next
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("QuantityInput", "changed", "value", *value)
			}
		}
	})
}
