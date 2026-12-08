package motion

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArcCounterOptions tune an ArcCounter.
type ArcCounterOptions struct {
	Format string
}

// ArcCounter draws an arc to value of total, counting inside.
func ArcCounter(label string, value, total float64, o ArcCounterOptions) ui.Element {
	c := ui.Current()
	finite("ArcCounter", value)
	finite("ArcCounter", total)
	if label == "" || total <= 0 || value < 0 || value > total {
		panic("motion: ArcCounter needs a label and 0 ≤ value ≤ total")
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	t := ui.Untrack(c.Theme)
	d, w := t.Space(24), t.Space(2)
	target := float32(value / total)
	frames := []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: target, Ease: ui.EaseOut}}
	frac := enterFrames(frames)
	root := ui.Box().Style(s.Width(d), s.Height(d)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleMeter).Label(label)
	return root.Children(func() {
		// Draw 不跟信号：effect 盯着动画值，动一格就重画一格。
		ui.Effect(func() { _, _ = frac.Get(), frac.Settled(); root.Repaint() })
		root.Draw(func(p *ui.Painter, r ui.Rect) {
			k := frac.Peek()
			cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-w)/2
			var track, arc ui.Path
			p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
			if k > 0 {
				p.Transform(ui.Rotation(-90).Around(cx, cy), func() {
					p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, k), w, s.Palette.Accent)
				})
			}
		})
		root.Children(func() {
			ui.Text(func() string {
				shown := float64(frac.Get()) * total
				if frac.Settled() {
					shown = value
				}
				return fmt.Sprintf(o.Format, shown)
			}).Style(
				s.FontWeight(s.Bold),
				s.FontSize(t.Rem(1.25)),
				s.FontFeatures("tnum"),
			).Label(func() string {
				return fmt.Sprintf(o.Format, float64(frac.Get())*total)
			})
		})
	})
}
