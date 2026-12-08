package finance

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dividend is one dividend payment; Name is optional.
type Dividend struct {
	Symbol, Name, Date string
	Amount             float64
}

// DividendsOptions word the card.
type DividendsOptions struct{ Title string }

// Dividends lists payments by date under their total.
func Dividends(payments []Dividend, currency string, o DividendsOptions) ui.Element {
	c := ui.Current()
	if len(payments) == 0 || currency == "" {
		panic("finance: Dividends needs payments and a currency")
	}
	total := 0.0
	for _, payment := range payments {
		if payment.Symbol == "" || payment.Date == "" || payment.Amount < 0 || !finite(payment.Amount) {
			panic(fmt.Sprintf("finance: Dividends payment %q needs a date and an amount of zero or more", payment.Symbol))
		}
		total += payment.Amount
	}
	if !finite(total) {
		panic("finance: Dividends total overflows")
	}
	def(&o.Title, "Dividends")
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("coins", o.Title, func() {
			money(total, currency).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, payment := range payments {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(payments)-1))), s.BorderWidth(0, 0, 1, 0)).Key(i)
				kit.Stagger(list, row, i).Children(func() {
					symbolTile(payment.Symbol)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						name := payment.Symbol
						if payment.Name != "" {
							name += " · " + payment.Name
						}
						ui.Text(name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
							ui.Icon(icon.Must("calendar")).Style(s.Width(12), s.Height(12))
							kit.Muted(payment.Date).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
						})
					})
					ui.Row().Style(s.NoShrink(true), s.TextColor(s.Palette.Success)).Children(func() {
						ui.Text("+").Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
						money(payment.Amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
					})
				})
			}
		})
	})
	return root
}
