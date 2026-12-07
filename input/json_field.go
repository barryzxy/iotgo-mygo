package input

import (
	"encoding/json"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JSONFieldOptions tune a JSONField.
type JSONFieldOptions struct {
	// Label, Placeholder and Error are caller copy.
	Label, Placeholder, Error string
}

// JSONField edits JSON and fades in validation errors.
func JSONField(value *string, o JSONFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: JSONField needs a value")
	}
	if o.Label == "" {
		o.Label = "JSON"
	}
	if o.Placeholder == "" {
		o.Placeholder = `{"name":"Crychic"}`
	}
	if o.Error == "" {
		o.Error = "Enter valid JSON."
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(o.Label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextArea(value).Lines(4, 10).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		changed(root, in)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if strings.TrimSpace(*value) != "" && !json.Valid([]byte(*value)) {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		}
	})
}
