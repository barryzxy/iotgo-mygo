package feedback

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProgressRingOptions tune a ProgressRing.
type ProgressRingOptions struct {
	// Format writes the percent; "%.0f%%" when empty.
	Format string
}

// ProgressRing is a circle whose arc draws to the value.
func ProgressRing(label string, value float64, o ProgressRingOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: ProgressRing needs a label")
	}
	v := fraction("ProgressRing", value)
	if o.Format == "" {
		o.Format = "%.0f%%"
	}
	t := c.Theme()
	size, w := t.Space(16), t.Space(1.5)
	root := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleProgress).Label(label).Range(0, 1, value)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	arc := root.AnimateTo("arc", v, ui.Smooth)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
		var track, fill ui.Path
		p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if arc > 0 {
			p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, arc), w, s.Palette.Accent) })
		}
	})
	return root.Children(func() {
		kit.Numeric(fmt.Sprintf(o.Format, value*100)).Style(s.FontWeight(s.Bold))
	})
}
