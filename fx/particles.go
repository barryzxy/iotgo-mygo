package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Particles drifts dots behind content, wrapping at the edges.
func Particles(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	const n = 40
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := phase(p, start, 30*time.Second)
		for i := range n {
			x := fract(rnd(i, 1) + laps(i, 3)*k)
			y := fract(rnd(i, 2) + laps(i, 4)*k)
			var dot ui.Path
			p.FillPath(dot.Circle(r.X+x*r.W, r.Y+y*r.H, t.Space(0.5)+t.Space(0.5)*rnd(i, 5)), s.Palette.Accent.Alpha(0.35))
		}
	})).Children(content)
}

// laps is whole crossings per loop: ±1 or ±2.
func laps(i int, salt uint32) float32 {
	v := float32(1 + int(rnd(i, salt)*2))
	if rnd(i, salt+10) < 0.5 {
		return -v
	}
	return v
}
