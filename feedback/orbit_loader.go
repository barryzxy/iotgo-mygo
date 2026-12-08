package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// OrbitLoader is a dot orbiting a ring.
)

func OrbitLoader(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: OrbitLoader needs a label")
	}
	t := ui.Untrack(c.Theme)
	size := t.Space(8)
	return ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true)).Role(ui.RoleProgress).Label(label).Range(0, 1, -1).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		cx, cy, d := r.X+r.W/2, r.Y+r.H/2, t.Space(2)
		rad := r.W/2 - d/2
		var ring ui.Path
		p.StrokePath(ring.Circle(cx, cy, rad), 1, s.Palette.Border)
		x, y := polar(cx, cy, rad, float64(p.Now().UnixMilli()%1100)/1100*360-90)
		p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Accent, d/2)
	})
}
