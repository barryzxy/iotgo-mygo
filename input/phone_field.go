package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PhoneFieldOptions tune a PhoneField.
type PhoneFieldOptions struct {
	// CountryCode and Placeholder are caller copy.
	CountryCode, Placeholder string
}

// PhoneField groups digits as they are typed.
func PhoneField(label string, value *string, o PhoneFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: PhoneField needs a value")
	}
	if o.CountryCode == "" {
		o.CountryCode = "+1"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(style.FontWeight(500))
		row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.CountryCode).Style(style.Padding(t.Space(2), 0, t.Space(2), t.Space(3)))
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sig_value := ptrString(value)
			in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(style.Grow(1), style.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
			wireChanged(root, in, func() {
				sig_value.Set(groupDigits(sig_value.Get(), []int{3, 3, 4}))
			})
		})
	})
}

// groupDigits groups digits by the given widths.
func groupDigits(s string, widths []int) string {
	d := asciiDigits(s)
	var parts []string
	for _, w := range widths {
		if len(d) <= w {
			break
		}
		parts = append(parts, d[:w])
		d = d[w:]
	}
	if d != "" {
		parts = append(parts, d)
	}
	return strings.Join(parts, " ")
}
