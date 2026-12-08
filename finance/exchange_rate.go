package finance

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExchangeRateOptions add a trend line; Per takes code, rate, code.
type ExchangeRateOptions struct {
	Points []float64
	Per    string
}

// ExchangeRate shows a pair "BASE/QUOTE" with rate, change and trend.
func ExchangeRate(pair string, rate, change float64, o ExchangeRateOptions) ui.Element {
	c := ui.Current()
	base, quote, ok := strings.Cut(pair, "/")
	if !ok || base == "" || quote == "" || strings.Contains(quote, "/") || rate <= 0 || !finite(rate) || !finite(change) || !finite(1/rate) {
		panic(fmt.Sprintf("finance: ExchangeRate %q needs a BASE/QUOTE pair, a positive rate and a finite change", pair))
	}
	if len(o.Points) == 1 {
		panic(fmt.Sprintf("finance: ExchangeRate %q needs two or more points", pair))
	}
	def(&o.Per, "1 %s = %s %s")
	t := ui.Untrack(c.Theme)
	coin := func(code string, i int) ui.Element {
		return ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(palette(t, i).Mix(t.Background, 0.82)), s.BorderWidth(2), s.BorderColor(s.Palette.
			Background)).Children(func() {
			ui.Text(code).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.TextColor(palette(t, i)), s.NoShrink(true))
		})
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.NoShrink(true)).Children(func() {
				coin(base, 0)
				coin(quote, 1).Style(s.MarginStart(-t.Space(1.5)))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(pair).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				kit.Muted(fmt.Sprintf(o.Per, quote, fmt.Sprintf("%.4f", 1/rate), base)).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
			})
			ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(t.Space(1))).Children(func() {
				kit.Numeric(fmt.Sprintf("%.4f", rate)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.2)), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				changePill(change)
			})
		})
		if len(o.Points) > 1 {
			sparkline(o.Points, changeInk(t, change).Mix(t.Accent, unit(change == 0))).Style(s.Height(t.Space(12)), s.Width(s.Fill))
		}
	})
	return root
}
