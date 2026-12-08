package dashboard

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScoreGoal is one scorecard goal.
type ScoreGoal struct {
	Label           string
	Current, Target float64
}

// ScorecardOptions word the card; Count and Of take numbers.
type ScorecardOptions struct{ Title, Met, Behind, Count, Of string }

// Scorecard lists goals with progress and a status per row.
func Scorecard(goals []ScoreGoal, o ScorecardOptions) ui.Element {
	c := ui.Current()
	if len(goals) == 0 {
		panic("dashboard: Scorecard needs goals")
	}
	names, met := make([]string, len(goals)), 0
	for i, goal := range goals {
		if goal.Current < 0 || goal.Target <= 0 || !finite(goal.Current) || !finite(goal.Target) || !finite(goal.Current/goal.Target) {
			panic(fmt.Sprintf("dashboard: Scorecard goal %q needs current of zero or more and a positive target", goal.Label))
		}
		names[i] = goal.Label
		if goal.Current >= goal.Target {
			met++
		}
	}
	unique("Scorecard", names)
	def(&o.Title, "Scorecard")
	def(&o.Met, "Met")
	def(&o.Behind, "Behind")
	def(&o.Count, "%d of %d met")
	def(&o.Of, "%s of %s")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("clipboard-check", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Count, met, len(goals)), t.Success.Mix(t.Warning, unit(met < len(goals))))
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, goal := range goals {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(goal.Label)
				done := goal.Current >= goal.Target
				text, ink, glyph := o.Behind, s.Palette.Warning, "circle-alert"
				if done {
					text, ink, glyph = o.Met, s.Palette.Success, "circle-check"
				}
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(i < len(goals)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(goals)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(list, row, i).Children(func() {
					ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(ink))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(goal.Label).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Of, number(goal.Current), number(goal.Target))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
						})
						progress(min(1, goal.Current/goal.Target), ink)
					})
					kit.Chip(text, ink)
				})
			}
		})
	})
	return root
}
