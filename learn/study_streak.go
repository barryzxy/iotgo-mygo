package learn

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StudyDay is one day's study minutes.
type StudyDay struct {
	Label   string
	Minutes int
	Today   bool
}

// StudyStreakOptions word the week; Goal is daily minutes.
type StudyStreakOptions struct {
	Title, Streak, Week, Minutes string
	Goal                         int
}

// StudyStreak shows a week of study days against a goal.
func StudyStreak(days []StudyDay, streak int, o StudyStreakOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Study streak")
	if len(days) == 0 || len(days) > 7 || streak < 0 || o.Goal < 0 {
		panic(fmt.Sprintf("learn: StudyStreak %q needs 1 to 7 days, a streak and a goal of at least 0", o.Title))
	}
	labels := make([]string, len(days))
	total, today := 0, 0
	for i, d := range days {
		if d.Minutes < 0 || d.Minutes > math.MaxInt-total {
			panic(fmt.Sprintf("learn: StudyStreak day %q has %d minutes", d.Label, d.Minutes))
		}
		total += d.Minutes
		labels[i] = d.Label
		if d.Today {
			today++
		}
	}
	unique("StudyStreak", labels)
	if today > 1 {
		panic(fmt.Sprintf("learn: StudyStreak %q has %d days marked today", o.Title, today))
	}
	def(&o.Streak, "%d-day streak")
	def(&o.Week, "%s this week")
	def(&o.Minutes, "%d min")
	if o.Goal == 0 {
		o.Goal = 20
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			flame := tile("flame", s.Palette.Warning, t.Space(11))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(flame, s.Transform{Scale: 0.5, Rotate: -20}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Streak, streak)).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
			kit.Chip(fmt.Sprintf(o.Week, fmt.Sprintf(o.Minutes, total)), s.Palette.Accent)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		week := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Justify(s.SpaceBetween))
		week.Children(func() {
			size := t.Space(8)
			for i, d := range days {
				share := float32(min(1, float64(d.Minutes)/float64(o.Goal)))
				met := d.Minutes >= o.Goal
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1.5), 0), s.Radius(t.Radius))
				if d.Today {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					col.Background(s.Palette.Accent.Alpha(0.08))
				}
				kit.Stagger(week, col, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					lab := ui.Text(d.Label).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					if d.Today {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						lab.TextColor(s.Palette.Accent)
					} else {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						lab.TextColor(s.Palette.TextMuted)
					}
					day := ui.Box().Size(size, size).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					grow := day.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
						ui.KeyframeOptions{Delay: time.Duration(i) * 60 * time.Millisecond})
					arc := grow * share
					if met {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						day.Background(s.Palette.Warning.Alpha(0.2 * grow)).TextColor(s.Palette.Warning)
					}
					day.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						w := t.Space(0.75)
						cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
						p.StrokePath(ring(cx, cy, rr), w, s.Palette.SurfaceHover)
						if arc > 0 {
							p.StrokePath(ring(cx, cy, rr).Trim(0, arc), w, s.Palette.Warning)
						}
					}))
					day.Children(func() {
						if met {
							glyph("flame", 16)
						}
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(o.Minutes, d.Minutes)).Style(s.FontSize(t.Rem(0.6)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
			}
		})
	})
	return root
}
