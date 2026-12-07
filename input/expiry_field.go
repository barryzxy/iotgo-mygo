package input

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExpiryFieldOptions tune an ExpiryField.
type ExpiryFieldOptions struct {
	// Label and Error are caller copy.
	Label, Error string
}

// ExpiryField formats MM/YY and validates its month.
func ExpiryField(value *string, o ExpiryFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: ExpiryField needs a value")
	}
	if o.Label == "" {
		o.Label = "Expiry"
	}
	if o.Error == "" {
		o.Error = "Use a month from 01 to 12."
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(value).Placeholder("MM/YY").Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.
			Background), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border))
		if changed(root, in) {
			*value = formatExpiry(*value)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(*value) == 5 && !validExpiry(*value) {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(o.Error).Style(style.TextColor(style.Palette.Danger), style.FontSize(t.Rem(0.85))), style.Transform{}, 0)
		}
	})
}

// formatExpiry inserts the MM/YY separator.
func formatExpiry(s string) string {
	d := asciiDigits(s)
	if len(d) > 4 {
		d = d[:4]
	}
	if len(d) > 2 {
		return d[:2] + "/" + d[2:]
	}
	return d
}

// validExpiry checks the month of a complete MM/YY value.
func validExpiry(s string) bool {
	month, err := strconv.Atoi(strings.TrimSuffix(s[:2], "/"))
	return err == nil && month >= 1 && month <= 12
}
