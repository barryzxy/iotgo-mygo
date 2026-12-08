package input

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MaskedFieldOptions tune a MaskedField.
type MaskedFieldOptions struct {
	// Label and Placeholder are caller copy.
	Label, Placeholder string
}

// MaskedField fills a mask such as ###-##-####.
func MaskedField(label string, value *string, mask string, o MaskedFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || !strings.Contains(mask, "#") {
		panic("input: MaskedField needs a value and digit slots")
	}
	if o.Label == "" {
		o.Label = label
	}
	if o.Placeholder == "" {
		o.Placeholder = mask
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(o.Label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, in, func() {
			sig_value.Set(applyDigitMask(sig_value.Get(), mask))
		})
	})
}

// applyDigitMask fills # slots with typed digits.
func applyDigitMask(text, mask string) string {
	digits := asciiDigits(text)
	var out strings.Builder
	at := 0
	for _, r := range mask {
		if r == '#' {
			if at >= len(digits) {
				return out.String()
			}
			out.WriteByte(digits[at])
			at++
		} else if at > 0 {
			out.WriteRune(r)
		}
	}
	return out.String()
}
