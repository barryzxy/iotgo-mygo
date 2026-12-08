package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Goal is one quarter's current and target values.
type Goal struct {
	Quarter string
	Current float64
	Target  float64
}

// GoalProgressOptions word the card; Of takes current and target.
type GoalProgressOptions struct{ Title, Of, Met string }

// GoalProgress shows goal bars by quarter; met goals turn green.
func GoalProgress(goals []Goal, o GoalProgressOptions) ui.Element {
	c := ui.Current()
	if len(goals) == 0 {
		panic("dashboard: GoalProgress needs goals")
	}
	names := make([]string, len(goals))
	for i, goal := range goals {
		if goal.Current < 0 || goal.Target <= 0 || !finite(goal.Current) || !finite(goal.Target) {
			panic(fmt.Sprintf("dashboard: GoalProgress %q needs current of zero or more and a positive target", goal.Quarter))
		}
		if !finite(100 * (goal.Current / goal.Target)) {
			panic(fmt.Sprintf("dashboard: GoalProgress %q percent overflows", goal.Quarter))
		}
		names[i] = goal.Quarter
	}
	unique("GoalProgress", names)
	def(&o.Title, "Goals")
	def(&o.Of, "%s of %s")
	def(&o.Met, "%d of %d met")
	met := 0
	for _, goal := range goals {
		if goal.Current >= goal.Target {
			met++
		}
	}
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("target", o.Title, func() { kit.Chip(fmt.Sprintf(o.Met, met, len(goals)), s.Palette.Success) })
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3.5)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			for i, goal := range goals {

				share := goal.Current / goal.Target
				done := share >= 1
				ink := t.Accent.Mix(t.Success, unit(done))
				line := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Key(goal.Quarter)

				kit.Stagger(list, line, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Text(goal.Quarter).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
						kit.Muted(fmt.Sprintf(o.Of, number(goal.Current), number(goal.Target))).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if done {
							ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Success))
						}
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*share)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.TextColor(ink), s.NoShrink(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
					})
					progress(min(1, share), ink)
				})
			}
		})
	})
	return root
}
