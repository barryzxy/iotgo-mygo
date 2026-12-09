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
		o.Placeholder = `{"name":"iotgo-mygo"}`
	}
	if o.Error == "" {
		o.Error = "Enter valid JSON."
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(o.Label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextArea(sig_value).Lines(4, 10).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, in, nil)
		// the error only stands while the text is non-empty JSON-less
		ui.Show(func() bool {
			text := sig_value.Get()
			return strings.TrimSpace(text) != "" && !json.Valid([]byte(text))
		}, func() {
			kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		})
	})
}
