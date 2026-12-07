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
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("target", o.Title, func() { kit.Chip(fmt.Sprintf(o.Met, met, len(goals)), s.Palette.Success) })
		// TODO(mygo 1.0): .Gap(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3.5)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			for i, goal := range goals {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(goal.Quarter)
				share := goal.Current / goal.Target
				done := share >= 1
				ink := t.Accent.Mix(t.Success, unit(done))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				line := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				kit.Stagger(list, line, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(goal.Quarter).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf(o.Of, number(goal.Current), number(goal.Target))).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if done {
							ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Success))
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
