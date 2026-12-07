package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IBANFieldOptions tune an IBANField.
type IBANFieldOptions struct {
	// Label and Error are caller copy.
	Label, Error string
}

// IBANField groups by four and validates the checksum.
func IBANField(value *string, o IBANFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: IBANField needs a value")
	}
	if o.Label == "" {
		o.Label = "IBAN"
	}
	if o.Error == "" {
		o.Error = "Check the IBAN checksum."
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(value).Placeholder(o.Label).Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.
			Background), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border))
		if changed(root, in) {
			*value = formatIBAN(*value)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ibanComplete(*value) && !ibanValid(*value) {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(o.Error).Style(style.TextColor(style.Palette.Danger), style.FontSize(t.Rem(0.85))), style.Transform{}, 0)
		}
	})
}

// formatIBAN uppercases and groups an IBAN by four.
func formatIBAN(s string) string {
	var clean strings.Builder
	for _, r := range strings.ToUpper(s) {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			clean.WriteRune(r)
		}
	}
	d := clean.String()
	if len(d) > 34 {
		d = d[:34]
	}
	var parts []string
	for len(d) > 4 {
		parts = append(parts, d[:4])
		d = d[4:]
	}
	if d != "" {
		parts = append(parts, d)
	}
	return strings.Join(parts, " ")
}

func ibanClean(s string) string {
	var out strings.Builder
	for _, r := range strings.ToUpper(s) {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func ibanComplete(s string) bool { return len(ibanClean(s)) >= 8 }

// ibanValid checks an IBAN's mod-97 checksum.
func ibanValid(s string) bool {
	clean := ibanClean(s)
	if len(clean) < 4 || len(clean) > 34 {
		return false
	}
	for i, r := range clean[:2] {
		if r < 'A' || r > 'Z' || clean[i+2] < '0' || clean[i+2] > '9' {
			return false
		}
	}
	rearranged := clean[4:] + clean[:4]
	mod := 0
	for _, r := range rearranged {
		switch {
		case r >= '0' && r <= '9':
			mod = (mod*10 + int(r-'0')) % 97
		case r >= 'A' && r <= 'Z':
			mod = (mod*100 + int(r-'A'+10)) % 97
		default:
			return false
		}
	}
	return mod == 1
}
