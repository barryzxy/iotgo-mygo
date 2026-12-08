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
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("landmark", o.Title, func() {
			if income > 0 {
				kit.Chip(fmt.Sprintf(o.Effective, fmt.Sprintf("%.1f%%", 100*(tax/income))), s.Palette.Accent)
			}
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, line := range []string{o.Income, o.Deductions, o.Taxable} {
				value, glyph := []float64{income, deductions, taxable}[i], []string{"arrow-down-left", "minus", "equal"}[i]
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Key(i)

				kit.Stagger(list, row, i).Children(func() {
					tile(glyph, palette(t, i)).Style(s.Width(t.Space(7)), s.Height(t.Space(7)))
					ui.Text(line).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					money(value, currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(3), 0, 0, 0), s.Margin(t.Space(1), 0, 0, 0), s.BorderColor(s.Palette.
				Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Text(o.Tax).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				money(tax, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			if income > 0 {
				split([]float64{max(0, income-tax), tax}, []string{o.Keep, o.Tax}, currency)
			}
		})
	})
	return root
}
