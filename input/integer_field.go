package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IntegerFieldOptions tune an IntegerField.
type IntegerFieldOptions struct {
	// Min and Max bound the value.
	Min, Max int
	// Step is what an arrow moves by; 1 when empty.
	Step int
	// Help and Error are caller copy.
	Help, Error string
}

// IntegerField types a whole number and nudges it by step.
func IntegerField(label string, value *int, o IntegerFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: IntegerField needs a value")
	}
	if o.Step < 0 || o.Min > o.Max {
		panic("input: IntegerField needs a valid range and step")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	text := ui.NewSignal(strconv.Itoa(*value))
	focused := ui.NewSignal[bool](false)
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		field := numberBase()
		push := func(n int) {
			if n == *value {
				return
			}
			*value = n
			text.Set(strconv.Itoa(n))
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("IntegerField", "changed", "value", n)
		}
		field.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			decrease := ui.ButtonBase()
			decrease.Label("Decrease " + label)
			decrease.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
			kit.Press(decrease).Children(func() { ui.Text("−") })
			decrease.OnClick(func() { push(min(o.Max, max(o.Min, *value-o.Step))) })
			typed := ui.TextInputBase(text)
			typed.Style(s.Grow(1))
			typed.Label(label)
			typed.OnFocus(func(on bool) { focused.Set(on) })
			wireChanged(root, typed, func() {
				if n, err := strconv.Atoi(text.Get()); err == nil && n >= o.Min && n <= o.Max {
					*value = n
				}
			})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			increase := ui.ButtonBase()
			increase.Label("Increase " + label)
			increase.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
			kit.Press(increase).Children(func() { ui.Text("+") })
			increase.OnClick(func() { push(min(o.Max, max(o.Min, *value+o.Step))) })
		})
		// What was typed is dropped when the field loses the focus without the
		// text being a number, so the read-out shows the value it holds again.
		ui.Watch(focused.Get, func(on, was bool) {
			if !on && was {
				text.Set(strconv.Itoa(*value))
			}
		})
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		field.Style(s.Width(s.Fill))
		field.Style(s.BorderWidth(1), s.BorderColor(func() s.Color {
			if o.Error != "" {
				return s.Palette.Danger
			}
			if focused.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}))
		if o.Error != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		} else if o.Help != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Help).Style(s.FontSize(t.Rem(0.85)))
		}
	})
}
