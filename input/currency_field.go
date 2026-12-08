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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			kit.Muted(o.Currency).Style(s.Padding(t.Space(2), 0, t.Space(2), t.Space(3)))
			sig_value := ptrFloat64(value)
			in := ui.NumberInput(sig_value, 0, 1000000000, 0.01).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
			wireChanged(root, in, nil)
			// Rounding the amount to cents is what leaving the field does, an event
			// in 1.0: polled from a view that runs once, it would happen never.
			in.OnFocus(func(on bool) {
				if !on {
					sig_value.Set(math.Round(sig_value.Get()*100) / 100)
				}
			})
		})
	})
}
