package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// IndeterminateBar is a segment sliding along a track.
)

func IndeterminateBar(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: IndeterminateBar needs a label")
	}
	t := ui.Untrack(c.Theme)
	rad := t.Space(0.75)
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	return ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(rad), s.Background(s.Palette.Border)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, -1).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		phase := float32(p.Now().UnixMilli()%1400) / 1400
		w := r.W * 0.3
		x := r.X - w + (r.W+w)*phase
		if rtl {
			x = r.X + r.W - (r.W+w)*phase
		}
		p.Clip(r, rad, func() { p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, s.Palette.Accent, rad) })
	})
}
