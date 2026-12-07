package input

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IPFieldOptions tune an IPField.
type IPFieldOptions struct {
	// Label, Placeholder and Error are caller copy.
	Label, Placeholder, Error string
}

// IPField edits four octets and validates their range.
func IPField(value *string, o IPFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: IPField needs a value")
	}
	if o.Label == "" {
		o.Label = "IP address"
	}
	if o.Placeholder == "" {
		o.Placeholder = "192.168.0.1"
	}
	if o.Error == "" {
		o.Error = "Each octet must be 0 through 255."
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column()
	root.Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	// pendingCaret holds where to put the caret once the field has the text the
	// octets were grouped into; -1 is that nothing is waiting.
	pendingCaret := ui.NewSignal[int](-1)
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value)
		in.Placeholder(o.Placeholder)
		in.Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		// Grouping the digits moves the caret along with the text it stands in.
		// It can only be moved once the field has the grouped text, which its own
		// binding does; this watch, made after it, runs next.
		ui.Watch(sig_value.Get, func(text, was string) {
			if at := pendingCaret.Peek(); at >= 0 && at <= len(text) {
				in.SetTextSelection(at, at)
				pendingCaret.Set(-1)
			}
		})
		wireChanged(root, in, func() {
			formatted := formatIPv4(sig_value.Get())
			if formatted != sig_value.Get() {
				sig_value.Set(formatted)
				pendingCaret.Set(len(formatted))
			}
		})
		// the error only stands once something is typed and it is not an address
		ui.Show(func() bool {
			text := sig_value.Get()
			return text != "" && !validIPv4(text)
		}, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(ui.Text(o.Error).Style(style.TextColor(style.Palette.Danger), style.FontSize(t.Rem(0.85))), style.Transform{}, 0)
		})
	})
}

// formatIPv4 groups digits and preserves typed octet boundaries.
func formatIPv4(s string) string {
	if strings.Contains(s, ".") {
		parts := strings.Split(s, ".")
		var octets []string
		for _, part := range parts {
			digits := asciiDigits(part)
			for len(digits) > 3 && len(octets) < 3 {
				octets = append(octets, digits[:3])
				digits = digits[3:]
			}
			octets = append(octets, digits)
		}
		if len(octets) > 4 {
			octets = octets[:4]
		}
		return strings.Join(octets, ".")
	}
	digits := asciiDigits(s)
	if len(digits) > 12 {
		digits = digits[:12]
	}
	var parts []string
	for len(digits) > 3 && len(parts) < 3 {
		parts = append(parts, digits[:3])
		digits = digits[3:]
	}
	if digits != "" {
		parts = append(parts, digits)
	}
	return strings.Join(parts, ".")
}

// validIPv4 checks all four octets' range.
func validIPv4(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 255 {
			return false
		}
	}
	return true
}
