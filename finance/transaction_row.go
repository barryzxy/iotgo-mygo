package finance

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TransactionRow shows one transaction; it fades in.
func TransactionRow(row Transaction, currency string) ui.Element {
	c := ui.Current()
	return kit.Arrive(txRow(row, currency), s.Transform{Y: ui.Untrack(c.Theme).Space(1)}, 0)
}

// txRow builds a transaction row without its arrival.
func txRow(row Transaction, currency string) ui.Element {
	c := ui.Current()
	if row.Merchant == "" || row.Category == "" || !finite(row.Amount) || currency == "" {
		panic(fmt.Sprintf("finance: TransactionRow %q needs a category, a finite amount and a currency", row.Merchant))
	}
	t := ui.Untrack(c.Theme)
	glyph, ink := row.Icon, palette(t, len(row.Category)+int(row.Category[0]))
	switch {
	case row.Amount > 0:
		ink = s.Palette.Success
		if glyph == "" {
			glyph = "arrow-down-left"
		}
	case glyph == "":
		glyph = "shopping-bag"
	}
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0))
	return root.Children(func() {
		tile(glyph, ink)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(row.Merchant).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
			meta := row.Category
			if row.When != "" {
				meta += " · " + row.When
			}
			kit.Muted(meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
		})
		amount := money(row.Amount, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true))
		if row.Amount > 0 {
			amount.Style(s.TextColor(s.Palette.Success))
		}
	})
}
