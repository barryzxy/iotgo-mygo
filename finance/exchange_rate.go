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
	t := c.Theme()
	coin := func(code string, i int) ui.Element {
		// TODO(mygo 1.0): .Background(palette(t, i).Mix(t.Background, 0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		return ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(palette(t, i).Mix(t.Background, 0.82)), s.BorderWidth(2), s.BorderColor(s.Palette.
			Background)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(code).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.TextColor(palette(t, i)), s.NoShrink(true))
		})
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.NoShrink(true)).Children(func() {
				coin(base, 0)
				coin(quote, 1).MarginStart(-t.Space(1.5))
			})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(pair).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Per, quote, fmt.Sprintf("%.4f", 1/rate), base)).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(t.Space(1))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf("%.4f", rate)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.2)), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				changePill(change)
			})
		})
		if len(o.Points) > 1 {
			// TODO(mygo 1.0): .Height(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sparkline(o.Points, changeInk(t, change).Mix(t.Accent, unit(change == 0))).Style(s.Height(t.Space(12)), s.Width(s.Fill))
		}
	})
	return root
}
