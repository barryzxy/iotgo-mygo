package agent

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CostMeterOptions word the label, budget and share.
type CostMeterOptions struct {
	Label, Budget, Used string
}

// CostMeter shows spend against a budget; digits roll.
func CostMeter(amount, budget float64, currency string, o CostMeterOptions) ui.Element {
	c := ui.Current()
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 || math.IsNaN(budget) || math.IsInf(budget, 0) ||
		budget <= 0 || currency == "" {
		panic(fmt.Sprintf("agent: CostMeter needs a finite amount, a budget and a currency, got %v of %v", amount, budget))
	}
	def(&o.Label, "Spend this month")
	def(&o.Budget, "Budget")
	def(&o.Used, "%.0f%% used")
	t := ui.Untrack(c.Theme)
	share := amount / budget
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			tile("coins", s.Palette.Accent, t.Space(7))
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.SingleLine(true))
			kit.Numeric(fmt.Sprintf(o.Used, share*100)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(meterInk(share)))
		})
		typography.Money(amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.5)))
		bar("spend", share, meterInk(share))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
			kit.Muted(o.Budget).Style(s.FontSize(t.Rem(0.75)), s.Grow(1))
			typography.Money(budget, currency).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		})
	})
}
