package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArcCounterOptions tune an ArcCounter.
type ArcCounterOptions struct {
	// Format writes the number; "%.0f" when empty.
	Format string
}

var climb = ui.Animation{Duration: 800 * time.Millisecond, Ease: ui.EaseOut}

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
	t := c.Theme()
	d, w := t.Space(24), t.Space(2)
	root := ui.Box().Style(s.Width(d), s.Height(d)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleMeter).Label(label).Range(0, total, value)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	fresh := ui.Local(root, "fresh", func() bool { return true })
	if *fresh {
		*fresh = false
		// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
		root.Jump("v", 0)
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	v := root.AnimateTo("v", float32(value/total), climb)
	shown := float64(v) * total
	if root.Settled("v") {
		shown = value
	}
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-w)/2
		var track, arc ui.Path
		p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if v > 0 {
			p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, v), w, s.Palette.Accent) })
		}
	})
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf(o.Format, shown).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)), s.FontFeatures("tnum"))
	})
}
