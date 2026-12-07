package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PortFieldOptions tune a PortField.
type PortFieldOptions struct {
	// Label and Error are caller copy.
	Label, Error string
}

// PortField edits a port from 1 through 65535.
func PortField(label string, value *int, o PortFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || *value < 0 {
		panic("input: PortField needs a value")
	}
	if o.Label == "" {
		o.Label = label
	}
	if o.Error == "" {
		o.Error = "Use a port from 1 through 65535."
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	text := ui.NewSignal(strconv.Itoa(*value))
	return root.Children(func() {
		ui.Text(o.Label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_text := text
		in := ui.TextInput(sig_text)
		in.Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		in.Label(o.Label)
		in.OnChange(func() {
			parsed, err := strconv.Atoi(text.Peek())
			if err == nil && parsed >= 1 && parsed <= 65535 {
				*value = parsed
				root.SetChanged()
				sound.Play(sound.Tick)
			}
		})
		in.OnFocus(func(on bool) {
			if !on {
				text.Set(strconv.Itoa(*value))
			}
		})
		// The warning follows what is typed, so it is a
		// branch and not an if the view body settled once.
		ui.Show(func() bool {
			if text.Get() == "" {
				return false
			}
			parsed, err := strconv.Atoi(text.Get())
			return err != nil || parsed < 1 || parsed > 65535
		}, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		})
	})
}
