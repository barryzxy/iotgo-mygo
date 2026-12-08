package dashboard

import (
	"fmt"
	"math/big"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MRROptions word the card; Net takes the signed net new.
type MRROptions struct{ Title, New, Expansion, Churn, Net string }

// MRR shows recurring revenue split into new, expansion and churn.
func MRR(current, new, expansion, churn float64, currency string, o MRROptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "MRR")
	if current < 0 || new < 0 || expansion < 0 || churn < 0 || !finite(current) || !finite(new) || !finite(expansion) || !finite(churn) || currency == "" {
		panic(fmt.Sprintf("dashboard: MRR %q needs finite amounts of zero or more and a currency", o.Title))
	}
	// Exact sum, rounded once, so cancellation keeps small nets.
	sum := big.NewFloat(new).SetPrec(2200)
	sum.Add(sum, big.NewFloat(expansion)).Sub(sum, big.NewFloat(churn))
	net, _ := sum.Float64()
	if !finite(net) {
		panic(fmt.Sprintf("dashboard: MRR %q net overflows", o.Title))
	}
	def(&o.New, "New")
	def(&o.Expansion, "Expansion")
	def(&o.Churn, "Churn")
	def(&o.Net, "Net new %s")
	peak := max(new, expansion, churn)
	if peak == 0 {
		peak = 1
	}
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("repeat", o.Title, func() {
			sign := ""
			if net > 0 {
				sign = "+"
			}
			kit.Chip(fmt.Sprintf(o.Net, sign+moneyText(net, currency)), changeOf(t, net))
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			typography.Money(current, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8))).ContentTransition(ui.ContentTransition{Numeric: true})
			for i, row := range []struct {
				name, glyph string
				value       float64
				ink         s.Color
			}{{o.New, "plus", new, s.Palette.Success}, {o.Expansion, "arrow-up-right", expansion, s.Palette.Accent}, {o.Churn, "minus", churn, s.Palette.Danger}} {
				line := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Key(i)
				kit.Stagger(list, line, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(row.ink.Alpha(0.12)), s.TextColor(row.ink)).Children(func() { ui.Icon(icon.Must(row.glyph)).Style(s.Width(12), s.Height(12)) })
						ui.Text(row.name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						typography.Money(row.value, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
					})
					progress(row.value/peak, row.ink)
				})
			}
		})
	})
	return root
}

// changeOf is green above zero, red below, else muted.
func changeOf(t *ui.Theme, v float64) s.Color {
	switch {
	case v > 0:
		return t.Success
	case v < 0:
		return t.Danger
	}
	return t.TextMuted
}
