package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimesheetOptions word the sheet; Target is daily hours (default 8).
type TimesheetOptions struct {
	Title, Total string
	Days         [7]string
	Target       float64
}

// Timesheet shows hours per day and total.
func Timesheet(hours []float64, o TimesheetOptions) ui.Element {
	c := ui.Current()
	if len(hours) != 7 {
		panic("schedule: Timesheet needs seven days")
	}
	def(&o.Title, "This week")
	def(&o.Total, "Total %.1f h")
	if o.Days == [7]string{} {
		o.Days = [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	}
	if o.Target == 0 {
		o.Target = 8
	}
	if o.Target < 0 || !finite(o.Target) {
		panic("schedule: Timesheet target must be positive")
	}
	total, peak := 0.0, o.Target
	for _, value := range hours {
		if value < 0 || !finite(value) {
			panic("schedule: Timesheet hours must be nonnegative")
		}
		total += value
		if !finite(total) {
			panic("schedule: Timesheet total overflow")
		}
		peak = max(peak, value)
	}
	t := c.Theme()
	barH := t.Space(28)
	root := card()
	root.Children(func() {
		kit.CardHead("timer", o.Title, func() { kit.Chip(fmt.Sprintf(o.Total, total), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chart := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End), s.Padding(t.Space(3)))
		chart.DrawOver(func(p *ui.Painter, r ui.Rect) {
			y := r.Y + t.Space(3) + t.Space(5) + barH*float32(1-o.Target/peak)
			for x := r.X + t.Space(3); x < r.X+r.W-t.Space(3); x += t.Space(2) {
				p.Line(x, y, min(x+t.Space(1), r.X+r.W-t.Space(3)), y, 1, s.Palette.TextMuted.Alpha(0.6))
			}
		})
		chart.Children(func() {
			for i, value := range hours {
				over := value > o.Target
				ink := s.Palette.Accent
				if over {
					ink = s.Palette.Warning
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(ink.Mix(t.Text, 0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf("%.1f", value)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Height(t.Space(4)), s.TextColor(ink.Mix(t.Text, 0.4)))
					// TODO(mygo 1.0): .Width(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(barH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					well := ui.Box().Style(s.Width(t.Space(6)), s.Height(barH), s.Radius(t.Space(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
					delay := time.Duration(i) * 40 * time.Millisecond
					frames := []ui.Keyframe{{Value: 0}}
					if delay > 0 {
						frames = append(frames, ui.Keyframe{At: delay})
					}
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					rise := well.Keyframes("rise", append(frames, ui.Keyframe{At: delay + 500*time.Millisecond, Value: 1, Ease: ui.EaseOut}))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					share := well.AnimateTo("share", float32(value/peak), ui.Smooth)
					well.Draw(func(p *ui.Painter, r ui.Rect) {
						h := r.H * share * rise
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ink, t.Space(1))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Days[i]).Style(s.FontSize(t.Rem(0.65)))
				})
			}
		})
	})
	return root
}
