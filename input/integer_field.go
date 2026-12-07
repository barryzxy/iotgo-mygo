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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	text := ui.Local(root, "text", func() string { return strconv.Itoa(*value) })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		field, typed := numberBase(), ui.Element{}
		stepped := false
		field.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			decrease := ui.ButtonBase().Label("Decrease "+label).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
			kit.Press(decrease).Children(func() { ui.Text("−") })
			typed = ui.TextInputBase(text).Style(s.Grow(1)).Label(label)
			if changed(root, typed) {
				if n, err := strconv.Atoi(*text); err == nil && n >= o.Min && n <= o.Max {
					*value = n
				}
			}
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			increase := ui.ButtonBase().Label("Increase "+label).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
			kit.Press(increase).Children(func() { ui.Text("+") })
			step := 0
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
			if decrease.Clicked() {
				step = -o.Step
			} else if increase.Clicked() {
				step = o.Step
			}
			if step != 0 {
				next := min(o.Max, max(o.Min, *value+step))
				if next != *value {
					*value = next
					stepped = true
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("IntegerField", "changed", "value", *value)
				}
			}
		})
		hot := typed.Focused()
		if stepped || !hot {
			*text = strconv.Itoa(*value)
		}
		border := s.Palette.Border
		if o.Error != "" {
			border = s.Palette.Danger
		} else if hot {
			border = s.Palette.Accent
		}
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		field.Style(s.Width(s.Fill)).Style(s.BorderWidth(1), s.BorderColor(border))
		if o.Error != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		} else if o.Help != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Help).Style(s.FontSize(t.Rem(0.85)))
		}
	})
}
