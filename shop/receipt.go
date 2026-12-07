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
	t := c.Theme()
	rule := func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(0), s.BorderColor(s.Palette.Border), s.BorderStyle(s.Dashed), s.BorderWidth(1, 0, 0, 0))
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			ui.Box().Size(t.Space(10), t.Space(10)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted)).
				Children(func() { ui.Icon(icon.Must("receipt")).Size(18, 18) })
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(number).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			if o.Meta != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Meta).Style(s.FontSize(t.Rem(0.75)), s.TextAlign(s.Center), s.Wrap(true))
			}
		})
		rule()
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		lines := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
		lines.Children(func() {
			for i, item := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start))
				kit.Stagger(lines, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(item.Product.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf(o.Each, item.Quantity, moneyText(item.Product.Price, currency))).Style(s.FontSize(t.Rem(0.75)))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(item.Product.Price*float64(item.Quantity), currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
			}
		})
		rule()
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			money(total, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)), s.NoShrink(true))
		})
	})
	return root
}
