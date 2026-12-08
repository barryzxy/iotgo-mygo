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
//
// 每一天的圆环长出来是一次性相位：Keyframes 建一次、带 stagger 延时，
// 画圆和底色都在绘制时读它，跑满就不再要帧。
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
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			flame := tile("flame", s.Palette.Warning, t.Space(11))
			kit.Arrive(flame, s.Transform{Scale: 0.5, Rotate: -20}, 0)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				kit.Numeric(fmt.Sprintf(o.Streak, streak)).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
			kit.Chip(fmt.Sprintf(o.Week, fmt.Sprintf(o.Minutes, total)), s.Palette.Accent)
		})
		week := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Justify(s.SpaceBetween))
		week.Children(func() {
			size := t.Space(8)
			for i, d := range days {
				share := float32(min(1, float64(d.Minutes)/float64(o.Goal)))
				met := d.Minutes >= o.Goal
				col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1.5), 0), s.Radius(t.Radius)).Key(i)
				if d.Today {
					col.Style(s.Background(s.Palette.Accent.Alpha(0.08)))
				}
				kit.Stagger(week, col, i).Children(func() {
					lab := ui.Text(d.Label).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					if d.Today {
						lab.Style(s.TextColor(s.Palette.Accent))
					} else {
						lab.Style(s.TextColor(s.Palette.TextMuted))
					}
					grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
						ui.KeyframeOptions{Delay: time.Duration(i) * 60 * time.Millisecond})
					day := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
					if met {
						day.Style(s.Background(func() s.Color { return t.Warning.Alpha(0.2 * grow.Get()) })).Style(s.TextColor(s.Palette.Warning))
					}
					day.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						w := t.Space(0.75)
						cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
						p.StrokePath(ring(cx, cy, rr), w, s.Palette.SurfaceHover)
						if arc := grow.Get() * share; arc > 0 {
							p.StrokePath(ring(cx, cy, rr).Trim(0, arc), w, s.Palette.Warning)
						}
					}))
					// 弧是画出来的：涨一段就请圆环重画一帧，否则它停在第一帧。
					ui.Effect(func() { grow.Get(); day.Repaint() })
					day.Children(func() {
						if met {
							glyph("flame", 16)
						}
					})
					kit.Muted(fmt.Sprintf(o.Minutes, d.Minutes)).Style(s.FontSize(t.Rem(0.6)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
			}
		})
	})
	return root
}
