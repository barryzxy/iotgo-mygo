package input

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CurrencyFieldOptions tune a CurrencyField.
type CurrencyFieldOptions struct {
	// Currency is the visible symbol or code.
	Currency string
}

// CurrencyField prefixes currency and rounds to cents on blur.
func CurrencyField(label string, value *float64, o CurrencyFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || !finite(*value) {
		panic("input: CurrencyField needs a finite value")
	}
	if o.Currency == "" {
		o.Currency = "$"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	wasFocused := ui.Local(root, "focused", func() bool { return false })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Currency).Style(s.Padding(t.Space(2), 0, t.Space(2), t.Space(3)))
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.NumberInput(value, 0, 1000000000, 0.01).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
			changed(root, in)
			if *wasFocused && !in.Focused() {
				*value = math.Round(*value*100) / 100
			}
			*wasFocused = in.Focused()
		})
	})
}
