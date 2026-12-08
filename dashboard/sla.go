package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SLAOptions word the card; Budget takes the error budget left.
type SLAOptions struct{ Title, Actual, Target, Met, Missed, Budget string }

// SLA shows met percent against target and error budget.
func SLA(actual, target float64, o SLAOptions) ui.Element {
	c := ui.Current()
	if actual < 0 || actual > 100 || target <= 0 || target > 100 || !finite(actual) || !finite(target) {
		panic("dashboard: SLA needs actual in [0,100] and target in (0,100]")
	}
	def(&o.Title, "SLA")
	def(&o.Actual, "%.2f%%")
	def(&o.Target, "Target %.2f%%")
	def(&o.Met, "Met")
	def(&o.Missed, "Missed")
	def(&o.Budget, "%s of error budget left")
	met := actual >= target
	left := 0.0
	switch {
	case target == 100 && actual == 100:
		left = 1
	case target < 100:
		left = max(0, 1-(100-actual)/(100-target))
	}
	t := ui.Untrack(c.Theme)
	ink := s.Palette.Success
	switch {
	case !met:
		ink = s.Palette.Danger
	case left < 0.25:
		ink = s.Palette.Warning
	}
	root := card()
	root.Children(func() {
		kit.CardHead("shield-check", o.Title, func() {
			if met {
				kit.Chip(o.Met, s.Palette.Success)
			} else {
				kit.Chip(o.Missed, s.Palette.Danger)
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
				kit.Numeric(fmt.Sprintf(o.Actual, actual)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.TextColor(ink), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				kit.Muted(fmt.Sprintf(o.Target, target)).Style(s.FontSize(t.Rem(0.8)), s.Padding(0, 0, t.Space(1), 0), s.Grow(1), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true))
			})
			progress(left, ink)
			kit.Muted(fmt.Sprintf(o.Budget, fmt.Sprintf("%.0f%%", 100*left))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}
