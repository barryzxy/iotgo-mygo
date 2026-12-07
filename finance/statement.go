package finance

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatementOptions word the card.
type StatementOptions struct{ In, Out, Total string }

// Statement shows a month's rows, money in and out, net.
func Statement(month string, rows []Transaction, currency string, o StatementOptions) ui.Element {
	c := ui.Current()
	if month == "" || len(rows) == 0 || currency == "" {
		panic("finance: Statement needs a month, rows and a currency")
	}
	def(&o.In, "Money in")
	def(&o.Out, "Money out")
	def(&o.Total, "Total")
	in, out := 0.0, 0.0
	for _, row := range rows {
		if !finite(row.Amount) {
			panic("finance: Statement row amount must be finite")
		}
		if row.Amount > 0 {
			in += row.Amount
		} else {
			out -= row.Amount
		}
	}
	total := in - out
	if !finite(in) || !finite(out) || !finite(total) {
		panic("finance: Statement total overflow")
	}
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("file-text", month, func() { kit.Chip(strconv.Itoa(len(rows)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3), t.Space(3), 0, t.Space(3))).Children(func() {
			fact(o.In, moneyText(in, currency))
			fact(o.Out, moneyText(out, currency))
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3)))
		list.Children(func() {
			for i, row := range rows {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				kit.Stagger(list, txRow(row, currency), i)
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).
			Children(func() {
				ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(total, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.TextColor(changeInk(t, total)), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
	})
	return root
}
