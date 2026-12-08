package finance

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Charge is one invoice line.
type Charge struct {
	Label  string
	Amount float64
}

// InvoiceOptions word the invoice; To and Date are caller meta.
type InvoiceOptions struct{ Subtotal, Tax, Total, To, Date string }

// Invoice shows lines, subtotal, tax, total and a status chip.
func Invoice(number, status string, lines []Charge, tax float64, currency string, o InvoiceOptions) ui.Element {
	c := ui.Current()
	if number == "" || status == "" || len(lines) == 0 || tax < 0 || !finite(tax) || currency == "" {
		panic(fmt.Sprintf("finance: Invoice %q needs a status, lines, tax of zero or more and a currency", number))
	}
	sub := 0.0
	for _, l := range lines {
		if l.Label == "" || !finite(l.Amount) {
			panic(fmt.Sprintf("finance: Invoice %q line %q needs a finite amount", number, l.Label))
		}
		sub += l.Amount
	}
	if !finite(sub + tax) {
		panic(fmt.Sprintf("finance: Invoice %q total overflows", number))
	}
	def(&o.Subtotal, "Subtotal")
	def(&o.Tax, "Tax")
	def(&o.Total, "Total")
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	pair := func(label string, value float64) {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			kit.Muted(label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
			money(value, currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
		})
	}
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			tile("file-text", s.Palette.Accent)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(number).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				meta := o.To
				if o.Date != "" && meta != "" {
					meta += " · "
				}
				if meta += o.Date; meta != "" {
					kit.Muted(meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
				}
			})
			kit.Arrive(kit.Chip(status, s.Palette.Accent), s.Transform{Scale: 0.8}, 150*time.Millisecond)
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3), 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 1, 0))
		list.Children(func() {
			for i, l := range lines {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Key(i)
				kit.Stagger(list, row, i).Children(func() {
					ui.Text(l.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					money(l.Amount, currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
			pair(o.Subtotal, sub)
			pair(o.Tax, tax)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			money(sub+tax, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.2)), s.NoShrink(true))
		})
	})
	return root
}
