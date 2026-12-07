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
	t := c.Theme()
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
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
				kit.Numeric(fmt.Sprintf(o.Actual, actual)).Bold().FontSize(t.Rem(1.8)).TextColor(ink).Shrink(0).
					ContentTransition(ui.ContentTransition{Numeric: true})
				kit.Muted(fmt.Sprintf(o.Target, target)).FontSize(t.Rem(0.8)).Padding(0, 0, t.Space(1), 0).Grow(1).MinWidth(0).
					TextAlign(s.End).SingleLine()
			})
			progress(left, ink)
			kit.Muted(fmt.Sprintf(o.Budget, fmt.Sprintf("%.0f%%", 100*left))).FontSize(t.Rem(0.75)).Shrink(0).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}
