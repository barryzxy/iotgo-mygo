package finance

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TaxSummaryOptions word the card; Effective takes the rate.
type TaxSummaryOptions struct{ Title, Income, Deductions, Taxable, Tax, Effective, Keep string }

// TaxSummary shows income, deductions, taxable income and tax due.
func TaxSummary(income, deductions, rate float64, currency string, o TaxSummaryOptions) ui.Element {
	c := ui.Current()
	if income < 0 || deductions < 0 || rate < 0 || rate > 1 || !finite(income) || !finite(deductions) || !finite(rate) || currency == "" {
		panic("finance: TaxSummary has invalid data")
	}
	def(&o.Title, "Tax summary")
	def(&o.Income, "Income")
	def(&o.Deductions, "Deductions")
	def(&o.Taxable, "Taxable income")
	def(&o.Tax, "Tax due")
	def(&o.Effective, "%s effective")
	def(&o.Keep, "Take-home")
	taxable := max(0, income-deductions)
	tax := taxable * rate
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("landmark", o.Title, func() {
			if income > 0 {
				kit.Chip(fmt.Sprintf(o.Effective, fmt.Sprintf("%.1f%%", 100*(tax/income))), s.Palette.Accent)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, line := range []string{o.Income, o.Deductions, o.Taxable} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				value, glyph := []float64{income, deductions, taxable}[i], []string{"arrow-down-left", "minus", "equal"}[i]
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
				kit.Stagger(list, row, i).Children(func() {
					tile(glyph, palette(t, i)).Style(s.Width(t.Space(7)), s.Height(t.Space(7)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(line).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(value, currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
			}
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(3), 0, 0, 0), s.Margin(t.Space(1), 0, 0, 0), s.BorderColor(s.Palette.
				Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Text(o.Tax).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(tax, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			if income > 0 {
				split([]float64{max(0, income-tax), tax}, []string{o.Keep, o.Tax}, currency)
			}
		})
	})
	return root
}
