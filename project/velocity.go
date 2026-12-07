package project

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sprint is one sprint's completed points.
type Sprint struct {
	Name   string
	Points int
}

// VelocityOptions word the chart; Average takes the mean.
type VelocityOptions struct{ Title, Average string }

// Velocity shows points per sprint bars against their average.
func Velocity(sprints []Sprint, o VelocityOptions) ui.Element {
	c := ui.Current()
	if len(sprints) == 0 {
		panic("project: Velocity needs sprints")
	}
	def(&o.Title, "Velocity")
	def(&o.Average, "Avg %.0f pts")
	maxPoints, sum := 1, 0.0
	for _, sprint := range sprints {
		if sprint.Name == "" || sprint.Points < 0 {
			panic(fmt.Sprintf("project: Velocity %q has an invalid sprint %q", o.Title, sprint.Name))
		}
		maxPoints = max(maxPoints, sprint.Points)
		sum += float64(sprint.Points)
	}
	mean := sum / float64(len(sprints))
	t := c.Theme()
	barH := t.Space(30)
	root := card()
	root.Children(func() {
		kit.CardHead("chart-column", o.Title, func() { kit.Chip(fmt.Sprintf(o.Average, mean), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chart := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End), s.Padding(t.Space(3)))
		chart.DrawOver(func(p *ui.Painter, r ui.Rect) {
			y := r.Y + t.Space(3) + t.Space(5) + barH*(1-float32(mean)/float32(maxPoints))
			for x := r.X + t.Space(3); x < r.X+r.W-t.Space(3); x += t.Space(2) {
				p.Line(x, y, min(x+t.Space(1), r.X+r.W-t.Space(3)), y, 1, s.Palette.TextMuted.Alpha(0.6))
			}
		})
		chart.Children(func() {
			for i, sprint := range sprints {
				latest := i == len(sprints)-1
				ink := s.Palette.Accent.Alpha(0.45)
				if latest {
					ink = s.Palette.Accent
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(sprint.Points)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Height(t.Space(4)))
					// TODO(mygo 1.0): .MaxWidth(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(barH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					well := ui.Box().Style(s.Width(s.Fill), s.MaxWidth(t.Space(10)), s.Height(barH))
					delay := time.Duration(i) * 50 * time.Millisecond
					frames := []ui.Keyframe{{Value: 0}}
					if delay > 0 {
						frames = append(frames, ui.Keyframe{At: delay})
					}
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					rise := well.Keyframes("rise", append(frames, ui.Keyframe{At: delay + 600*time.Millisecond, Value: 1, Ease: ui.EaseOut}))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					share := well.AnimateTo("share", float32(sprint.Points)/float32(maxPoints), ui.Smooth)
					well.Draw(func(p *ui.Painter, r ui.Rect) {
						h := r.H * share * rise
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ink, t.Space(1))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(sprint.Name).Style(s.FontSize(t.Rem(0.65)), s.SingleLine(true), s.MinWidth(0))
				})
			}
		})
	})
	return root
}
