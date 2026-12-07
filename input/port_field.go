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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	text := ui.Local(root, "text", func() string { return strconv.Itoa(*value) })
	return root.Children(func() {
		ui.Text(o.Label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(text).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(o.Label)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if in.Changed() {
			parsed, err := strconv.Atoi(*text)
			if err == nil && parsed >= 1 && parsed <= 65535 {
				*value = parsed
				root.SetChanged()
				sound.Play(sound.Tick)
			}
		}
		if !in.Focused() {
			*text = strconv.Itoa(*value)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *text != "" {
			parsed, err := strconv.Atoi(*text)
			if err != nil || parsed < 1 || parsed > 65535 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
			}
		}
	})
}
