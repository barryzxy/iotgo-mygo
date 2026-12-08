package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeLeftBar is a bar draining until ends, total long.
func TimeLeftBar(label string, ends time.Time, total time.Duration) ui.Element {
	c := ui.Current()
	if label == "" || total <= 0 {
		panic("feedback: TimeLeftBar needs a label and a positive total")
	}
	t := ui.Untrack(c.Theme)
	rad := t.Space(0.75)
	left := min(max(ends.Sub(c.Now()), 0), total)
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	return ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(rad), s.Background(s.Palette.Border)).Role(ui.RoleProgress).Label(label).
		Range(0, total.Seconds(), left.Seconds()).Draw(func(p *ui.Painter, r ui.Rect) {
		rest := min(max(ends.Sub(p.Now()), 0), total)
		if rest > 0 {
			p.AnimationFrame()
		}
		k := float32(rest) / float32(total)
		col := s.Palette.Accent
		if k < 0.2 {
			col = t.Accent.Mix(t.Danger, 1-k/0.2)
		}
		w := r.W * k
		x := r.X
		if rtl {
			x = r.X + r.W - w
		}
		p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, col, rad)
	})
}
