package finance

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoanCalcOptions word the card; Year and Years take the term.
type LoanCalcOptions struct{ Title, Payment, Amount, Rate, Term, Year, Years, Principal, Interest string }

// LoanCalc shows the monthly payment and cost split; rolls.
func LoanCalc(principal, annualRate float64, years int, currency string, o LoanCalcOptions) ui.Element {
	c := ui.Current()
	if principal <= 0 || annualRate < 0 || years <= 0 || years > 50 || !finite(principal) || !finite(annualRate) || currency == "" {
		panic("finance: LoanCalc needs a positive principal, a rate, 1–50 years and a currency")
	}
	def(&o.Title, "Loan")
	def(&o.Payment, "Monthly payment")
	def(&o.Amount, "Amount")
	def(&o.Rate, "Rate")
	def(&o.Term, "Term")
	def(&o.Year, "%d year")
	def(&o.Years, "%d years")
	def(&o.Principal, "Principal")
	def(&o.Interest, "Interest")
	payment := loanPayment(principal, annualRate, years)
	interest := 0.0
	for _, y := range amortize(payment, annualRate, years) {
		interest += y.interest
	}
	if !finite(interest) {
		panic("finance: LoanCalc interest overflows")
	}
	if !finite(annualRate * 100) {
		panic("finance: LoanCalc rate overflows")
	}
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("calculator", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Payment).Style(s.FontSize(t.Rem(0.8)))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(payment, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				fact(o.Amount, moneyText(principal, currency))
				fact(o.Rate, fmt.Sprintf("%.2f%%", annualRate*100))
				term := o.Years
				if years == 1 {
					term = o.Year
				}
				fact(o.Term, fmt.Sprintf(term, years))
			})
			split([]float64{principal, interest}, []string{o.Principal, o.Interest}, currency)
		})
	})
	return root
}

func loanPayment(principal, annualRate float64, years int) float64 {
	n := float64(years) * 12
	monthly := annualRate / 12
	if monthly == 0 {
		return principal / n
	}
	denominator := -math.Expm1(-n * math.Log1p(monthly))
	payment := principal * (monthly / denominator)
	if payment <= 0 || !finite(payment) {
		panic("finance: loan payment overflow")
	}
	return payment
}
