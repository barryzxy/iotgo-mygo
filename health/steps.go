package health

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepsOptions word the card; Week and Days add bars.
type StepsOptions struct {
	Title, Of, Left, Done string
	Week                  []int
	Days                  []string
}

// Steps shows a step count toward a daily goal.
func Steps(steps, goal int, o StepsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Steps")
	if steps < 0 || goal < 1 || len(o.Week) != len(o.Days) || len(o.Week) > 7 {
		panic(fmt.Sprintf("health: Steps %q needs steps of 0 or more, a goal and a label for each of up to 7 days", o.Title))
	}
	top := goal
	for _, n := range o.Week {
		if n < 0 {
			panic(fmt.Sprintf("health: Steps %q has a day of %d steps", o.Title, n))
		}
		top = max(top, n)
	}
	def(&o.Of, "of %s")
	def(&o.Left, "%s to go")
	def(&o.Done, "Goal reached")
	t := c.Theme()
	met := steps >= goal
	ink := s.Palette.Accent
	if met {
		ink = s.Palette.Success
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tile("footprints", ink, t.Space(11)), s.Transform{Scale: 0.6, Rotate: -15}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(number(steps)).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(o.Of, number(goal))).Style(s.FontSize(t.Rem(0.78)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
			})
		})
		// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		meter(float32(min(1, float64(steps)/float64(goal))), ink).Style(s.Height(t.Space(2)))
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(met)
		if met {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Chip(o.Done, s.Palette.Success), s.Transform{Scale: 0.7}, 0)
		} else {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Left, number(goal-steps))).Style(s.FontSize(t.Rem(0.78)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		}
		if len(o.Week) == 0 {
			return
		}
		// TODO(mygo 1.0): .Height(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		week := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(24)), s.Gap(t.Space(1.5)), s.Align(s.End))
		week.Children(func() {
			for i, n := range o.Week {
				share := float32(float64(n) / float64(top))
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Justify(s.End))
				col.Children(func() {
					bar := ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					grow := bar.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
						ui.KeyframeOptions{Delay: time.Duration(i) * 50 * time.Millisecond})
					day := s.Palette.Accent.Alpha(0.35)
					if n >= goal {
						day = s.Palette.Success
					}
					bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						h := r.H * share * grow
						p.Fill(ui.Rect{X: r.X + r.W*0.2, Y: r.Y + r.H - h, W: r.W * 0.6, H: h}, day, t.Space(1))
					}))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Days[i]).Style(s.FontSize(t.Rem(0.62)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
			}
		})
	})
	return root
}
