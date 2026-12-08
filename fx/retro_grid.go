package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RetroGrid scrolls a perspective grid toward the viewer behind content.
func RetroGrid(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	gap := t.Space(12)
	const rows = 10
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := phase(p, start, 2*time.Second)
		horizon, cx := r.Y+r.H*0.4, r.X+r.W/2
		depth := r.Y + r.H - horizon
		for i := range rows {
			z := fract((float32(i) + k) / rows)
			y := horizon + depth*z*z
			p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Accent.Alpha(0.5*z))
		}
		for x := float32(0); x <= r.W; x += gap {
			segment(p, cx, horizon, cx+x*2, r.Y+r.H, 1, s.Palette.Accent.Alpha(0.5))
			segment(p, cx, horizon, cx-x*2, r.Y+r.H, 1, s.Palette.Accent.Alpha(0.5))
		}
	})).Children(content)
}
