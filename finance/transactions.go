package finance

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Transaction is one merchant transaction; When and Icon are optional.
type Transaction struct {
	Merchant, Category string
	Amount             float64
	When, Icon         string
}

// TransactionsOptions word the card and its empty state.
type TransactionsOptions struct{ Title, Empty string }

// Transactions lists rows under day headings, income in green.
func Transactions(rows []Transaction, currency string, o TransactionsOptions) ui.Element {
	c := ui.Current()
	if currency == "" {
		panic("finance: Transactions needs a currency")
	}
	def(&o.Title, "Transactions")
	def(&o.Empty, "No transactions yet")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("receipt", o.Title, func() { kit.Chip(fmt.Sprint(len(rows)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			if len(rows) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(6), 0), s.TextColor(s.Palette.TextMuted)).Children(func() {
					ui.Icon(icon.Must("receipt")).Size(24, 24)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
				return
			}
			day := ""
			for i, row := range rows {
				if row.When != "" && row.When != day {
					day = row.When
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(fmt.Sprintf("day %q %d", day, i))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(strings.ToUpper(day)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(t.Space(2), 0, t.Space(0.5), 0))
				}
				c.Key(i)
				row.When = ""
				kit.Stagger(list, txRow(row, currency), i)
			}
		})
	})
	return root
}
