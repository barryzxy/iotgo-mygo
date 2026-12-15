package finance

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Transaction 是一笔商户交易；When 与 Icon 可省。
type Transaction struct {
	Merchant, Category string
	Amount             float64
	When, Icon         string
}

// TransactionsOptions 给卡片和它的空态配文案。
type TransactionsOptions struct{ Title, Empty string }

// Transactions 按日期标题分行列出，进账用绿。
func Transactions(rows []Transaction, currency string, o TransactionsOptions) ui.Element {
	c := ui.Current()
	if currency == "" {
		panic("finance: Transactions needs a currency")
	}
	def(&o.Title, "Transactions")
	def(&o.Empty, "No transactions yet")
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("receipt", o.Title, func() { kit.Chip(fmt.Sprint(len(rows)), s.Palette.TextMuted) })
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			if len(rows) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(6), 0), s.TextColor(s.Palette.TextMuted)).Children(func() {
					ui.Icon(icon.Must("receipt")).Style(s.Width(24), s.Height(24))
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
				return
			}
			day := ""
			for i, row := range rows {
				if row.When != "" && row.When != day {
					day = row.When
					kit.Muted(strings.ToUpper(day)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(t.Space(2), 0, t.Space(0.5), 0)).Key(fmt.Sprintf("day %q %d", day, i))
				}

				row.When = ""
				kit.Stagger(list, txRow(row, currency), i).Key(i)

			}
		})
	})
	return root
}
