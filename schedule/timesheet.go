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
	t := ui.Untrack(c.Theme)
	barH := t.Space(28)
	root := card()
	root.Children(func() {
		kit.CardHead("timer", o.Title, func() { kit.Chip(fmt.Sprintf(o.Total, total), s.Palette.Accent) })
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
				// 从主题读：下面要把这一色混向文本色，而 Color.Mix 把 palette
				// 符号色当黑色参与混合，数字会黑成一片。
				ink := t.Accent
				if over {
					ink = t.Warning
				}
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					kit.Numeric(fmt.Sprintf("%.1f", value)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Height(t.Space(4)), s.TextColor(ink.Mix(t.Text, 0.4)))
					well := ui.Box().Style(s.Width(t.Space(6)), s.Height(barH), s.Radius(t.Space(1)), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
					delay := time.Duration(i) * 40 * time.Millisecond
					frames := []ui.Keyframe{{Value: 0}}
					if delay > 0 {
						frames = append(frames, ui.Keyframe{At: delay})
					}
					// The bar's height is its share of the peak times how far the
					// staggered keyframe has risen; the share is the value's own, read
					// once because the hours are given to the view, and the rise is asked
					// where it is on every frame it moves.
					rise := ui.Keyframes(append(frames, ui.Keyframe{At: delay + 500*time.Millisecond, Value: 1, Ease: ui.EaseOut}))
					share := float32(value / peak)
					well.Draw(func(p *ui.Painter, r ui.Rect) {
						h := r.H * share * rise.Peek()
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ink, t.Space(1))
					})
					// A Draw does not follow what it reads: the bar rises only if
					// something asks the well for a frame each time the keyframe
					// moves, which is what the effect does.
					ui.Effect(func() { rise.Get(); well.Repaint() })
					kit.Muted(o.Days[i]).Style(s.FontSize(t.Rem(0.65)))
				}).Key(i)
			}
		})
	})
	return root
}
