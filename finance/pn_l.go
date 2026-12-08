package finance

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PnLOptions word the card; a positive Basis adds percent.
type PnLOptions struct {
	Label, Period string
	Basis         float64
}

// PnL shows profit and loss in sign color; rolls.
func PnL(value float64, currency string, o PnLOptions) ui.Element {
	c := ui.Current()
	if !finite(value) || currency == "" || o.Basis < 0 || !finite(o.Basis) {
		panic("finance: PnL needs a finite value, a currency and a basis of zero or more")
	}
	change := 0.0
	if o.Basis > 0 {
		change = 100 * (value / o.Basis)
		if !finite(change) {
			panic("finance: PnL change overflows")
		}
	}
	def(&o.Label, "Profit and loss")
	t := ui.Untrack(c.Theme)
	ink := changeInk(t, value)
	glyph := "trending-up"
	if value < 0 {
		glyph = "trending-down"
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile(glyph, ink)
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Period != "" {
				kit.Chip(o.Period, s.Palette.TextMuted)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			amount := ui.Row().Style(s.Grow(1), s.MinWidth(0))
			amount.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get)).Children(func() {
				sign := ""
				if value > 0 {
					sign = "+"
				}
				ui.Text(sign).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.NoShrink(true))
				money(value, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			if o.Basis > 0 {
				changePill(change)
			}
		})
	})
	return root
}
