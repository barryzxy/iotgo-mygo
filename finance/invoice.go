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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	pair := func(label string, value float64) {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			money(value, currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
		})
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			tile("file-text", s.Palette.Accent)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(number).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				meta := o.To
				if o.Date != "" && meta != "" {
					meta += " · "
				}
				if meta += o.Date; meta != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
				}
			})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Chip(status, s.Palette.Accent), s.Transform{Scale: 0.8}, 150*time.Millisecond)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3), 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 1, 0))
		list.Children(func() {
			for i, l := range lines {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(l.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(l.Amount, currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
			pair(o.Subtotal, sub)
			pair(o.Tax, tax)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			money(sub+tax, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.2)), s.NoShrink(true))
		})
	})
	return root
}
