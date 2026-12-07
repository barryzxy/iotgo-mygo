package finance

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MortgageOptions word the card; Year takes the year number.
type MortgageOptions struct{ Title, Payment, Year, Principal, Interest string }

// Mortgage charts principal against interest each year.
func Mortgage(principal, annualRate float64, years int, currency string, o MortgageOptions) ui.Element {
	c := ui.Current()
	if principal <= 0 || annualRate < 0 || years <= 0 || years > 50 || !finite(principal) || !finite(annualRate) || currency == "" {
		panic("finance: Mortgage needs a positive principal, a rate and 1–50 years")
	}
	def(&o.Title, "Mortgage")
	def(&o.Payment, "Monthly payment")
	def(&o.Year, "Year %d")
	def(&o.Principal, "Principal")
	def(&o.Interest, "Interest")
	payment := loanPayment(principal, annualRate, years)
	plan := amortize(payment, annualRate, years)
	interest, peak := 0.0, 0.0
	for _, s := range plan {
		interest += s.interest
		peak = max(peak, s.principal+s.interest)
	}
	if !finite(interest) || !finite(peak) {
		panic("finance: Mortgage yearly totals overflow")
	}
	t := c.Theme()
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("house", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Payment).Style(style.FontSize(t.Rem(0.8)))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(payment, currency).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.6)), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			// TODO(mygo 1.0): .Height(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chart := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(30)))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := chart.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				slot := r.W / float32(years)
				w := max(1, slot*0.7)
				for y, s := range plan {
					x := r.X + slot*float32(y) + (slot-w)/2
					hp := r.H * float32(s.principal/peak) * grow
					hi := r.H * float32(s.interest/peak) * grow
					p.Fill(ui.Rect{X: x, Y: r.Y + r.H - hp, W: w, H: hp}, palette(t, 0), 0)
					p.Fill(ui.Rect{X: x, Y: r.Y + r.H - hp - hi, W: w, H: hi}, palette(t, 1), 0)
				}
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, style.Palette.Border, 0)
			}))
			ui.Row().Style(style.Width(style.Fill)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Year, 1)).Style(style.FontSize(t.Rem(0.7)), style.Grow(1))
				if years > 1 {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(o.Year, years)).Style(style.FontSize(t.Rem(0.7)), style.NoShrink(true))
				}
			})
			split([]float64{principal, interest}, []string{o.Principal, o.Interest}, currency)
		})
	})
	return root
}

type year struct{ principal, interest float64 }

// amortize splits yearly payments; month k repays payment·(1+m)^-(n-k+1).
func amortize(payment, annualRate float64, years int) []year {
	plan := make([]year, years)
	n, m := years*12, annualRate/12
	for k := 1; k <= n; k++ {
		paid, owed := payment, 0.0
		if m > 0 {
			j := -float64(n-k+1) * math.Log1p(m)
			paid, owed = payment*math.Exp(j), payment*-math.Expm1(j)
		}
		plan[(k-1)/12].principal += paid
		plan[(k-1)/12].interest += owed
	}
	return plan
}
