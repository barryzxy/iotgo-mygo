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
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pendingCaret := ui.Local(root, "pendingCaret", func() int { return -1 })
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(value).Placeholder(o.Placeholder).Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		if *pendingCaret >= 0 {
			in.SetTextSelection(*pendingCaret, *pendingCaret)
			*pendingCaret = -1
		}
		if changed(root, in) {
			formatted := formatIPv4(*value)
			if formatted != *value {
				*value = formatted
				*pendingCaret = len(formatted)
			}
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *value != "" && !validIPv4(*value) {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(o.Error).Style(style.TextColor(style.Palette.Danger), style.FontSize(t.Rem(0.85))), style.Transform{}, 0)
		}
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
