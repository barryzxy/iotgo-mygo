package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReceiptOptions word the slip; Meta sits under the number.
type ReceiptOptions struct{ Title, Total, Each, Meta string }

// Receipt is an itemized slip with dashed rules and total.
func Receipt(number string, items []CartItem, currency string, o ReceiptOptions) ui.Element {
	c := ui.Current()
	if number == "" || len(items) == 0 || currency == "" {
		panic(fmt.Sprintf("shop: Receipt %q needs items and a currency", number))
	}
	total := 0.0
	for _, item := range items {
		validProduct("Receipt", item.Product)
		if item.Quantity <= 0 {
			panic(fmt.Sprintf("shop: Receipt %q line %q needs a quantity", number, item.Product.Name))
		}
		total += item.Product.Price * float64(item.Quantity)
	}
	def(&o.Title, "Receipt")
	def(&o.Total, "Total")
	def(&o.Each, "%d × %s")
	t := ui.Untrack(c.Theme)
	rule := func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(0), s.BorderColor(s.Palette.Border), s.BorderStyle(s.Dashed), s.BorderWidth(1, 0, 0, 0))
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted)).
				Children(func() { ui.Icon(icon.Must("receipt")).Style(s.Width(18), s.Height(18)) })
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			kit.Numeric(number).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			if o.Meta != "" {
				kit.Muted(o.Meta).Style(s.FontSize(t.Rem(0.75)), s.TextAlign(s.Center), s.Wrap(true))
			}
		})
		rule()
		lines := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
		lines.Children(func() {
			for i, item := range items {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Key(i)
				kit.Stagger(lines, row, i).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						ui.Text(item.Product.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
						kit.Muted(fmt.Sprintf(o.Each, item.Quantity, moneyText(item.Product.Price, currency))).Style(s.FontSize(t.Rem(0.75)))
					})
					money(item.Product.Price*float64(item.Quantity), currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
			}
		})
		rule()
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			money(total, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)), s.NoShrink(true))
		})
	})
	return root
}
