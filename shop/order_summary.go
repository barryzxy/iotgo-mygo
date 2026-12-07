package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SummaryLine is one order amount; negative ones are discounts.
type SummaryLine struct {
	Label  string
	Amount float64
}

// OrderSummaryOptions word the summary.
type OrderSummaryOptions struct{ Title, Total string }

// OrderSummary shows lines, green discounts and a rolling total.
func OrderSummary(lines []SummaryLine, currency string, o OrderSummaryOptions) ui.Element {
	c := ui.Current()
	if len(lines) == 0 || currency == "" {
		panic("shop: OrderSummary needs lines and a currency")
	}
	total := 0.0
	for _, line := range lines {
		if line.Label == "" || !finite(line.Amount) {
			panic(fmt.Sprintf("shop: OrderSummary line %q needs a label and a finite amount", line.Label))
		}
		total += line.Amount
	}
	def(&o.Title, "Order summary")
	def(&o.Total, "Total")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		kit.CardHead("receipt", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			for i, line := range lines {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center))
				kit.Stagger(root, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(line.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					amount := signedMoney(line.Amount, currency).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{Numeric: true})
					if line.Amount < 0 {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						amount.TextColor(s.Palette.Success)
					}
				})
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			signedMoney(total, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.2))).ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}
