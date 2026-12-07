package input

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardNumberFieldOptions tune a CardNumberField.
type CardNumberFieldOptions struct {
	// Label is caller copy.
	Label string
}

// CardNumberField groups card digits and swaps its brand icon.
func CardNumberField(value *string, o CardNumberFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: CardNumberField needs a value")
	}
	if o.Label == "" {
		o.Label = "Card number"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sig := ptrString(value)
			in := ui.TextInputBase(sig).Placeholder(o.Label).Style(style.Grow(1), style.Padding(t.Space(2), t.Space(3)))
			wireChanged(root, in, func() { sig.Set(groupCardDigits(sig.Get())) })
			ui.Icon(icon.Must(cardBrandIcon(*value))).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted)).
				ContentTransition(ui.ContentTransition{})
		})
	})
}

// groupCardDigits formats card digits in fours.
func groupCardDigits(s string) string {
	d := asciiDigits(s)
	if len(d) > 19 {
		d = d[:19]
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

// cardBrandIcon picks an icon from a card prefix.
func cardBrandIcon(s string) string {
	digits := asciiDigits(s)
	if strings.HasPrefix(digits, "4") {
		return "credit-card-check"
	}
	if strings.HasPrefix(digits, "34") || strings.HasPrefix(digits, "37") {
		return "landmark"
	}
	if strings.HasPrefix(digits, "5") {
		return "wallet-cards"
	}
	if len(digits) >= 4 {
		if n, err := strconv.Atoi(digits[:4]); err == nil && n >= 2221 && n <= 2720 {
			return "wallet-cards"
		}
	}
	return "credit-card"
}
