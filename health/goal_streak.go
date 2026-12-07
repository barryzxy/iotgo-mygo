package health

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GoalStreakOptions word the card; Day and Days take the streak.
type GoalStreakOptions struct{ Title, Day, Days, Best, Met, Missed string }

// GoalStreak counts days in a row a goal was met.
func GoalStreak(days []bool, o GoalStreakOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Goal streak")
	if len(days) == 0 || len(days) > 31 {
		panic(fmt.Sprintf("health: GoalStreak %q needs 1 to 31 days", o.Title))
	}
	def(&o.Day, "%d day in a row")
	def(&o.Days, "%d days in a row")
	def(&o.Best, "Best %d")
	def(&o.Met, "Day %d, met")
	def(&o.Missed, "Day %d, missed")
	streak, best, run := 0, 0, 0
	for _, m := range days {
		if m {
			run++
		} else {
			run = 0
		}
		best = max(best, run)
	}
	streak = run
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			ink := s.Palette.Warning
			if streak == 0 {
				ink = s.Palette.TextMuted
			}
			flame := tile("flame", ink, t.Space(12))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(flame, s.Transform{Scale: 0.5, Rotate: -20}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				word := fmt.Sprintf(o.Days, streak)
				if streak == 1 {
					word = fmt.Sprintf(o.Day, streak)
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(word).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
			kit.Chip(fmt.Sprintf(o.Best, best), s.Palette.Accent)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		dots := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5)))
		dots.Children(func() {
			for i, m := range days {
				label := fmt.Sprintf(o.Missed, i+1)
				if m {
					label = fmt.Sprintf(o.Met, i+1)
				}
				d := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Radius(999)).Label(label)
				inTail := m && i >= len(days)-streak
				switch {
				case inTail:
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					d.Style(s.Background(s.Palette.Warning))
				case m:
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					d.Style(s.Background(s.Palette.Warning.Alpha(0.35)))
				default:
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					d.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				}
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(d, s.Transform{Scale: 0.3}, time.Duration(i)*25*time.Millisecond)
			}
		})
	})
	return root
}
