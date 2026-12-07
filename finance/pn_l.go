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
	t := c.Theme()
	ink := changeInk(t, value)
	glyph := "trending-up"
	if value < 0 {
		glyph = "trending-down"
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile(glyph, ink)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Period != "" {
				kit.Chip(o.Period, s.Palette.TextMuted)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			amount := ui.Row().Style(s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			amount.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get)).Children(func() {
				sign := ""
				if value > 0 {
					sign = "+"
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(sign).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.NoShrink(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(value, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			if o.Basis > 0 {
				changePill(change)
			}
		})
	})
	return root
}
