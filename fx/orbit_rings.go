package fx

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbitRings turns dots on concentric rings behind content.
func OrbitRings(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	cols := palette(t)[:3]
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := float64(phase(p, start, 12*time.Second))
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		for i, col := range cols {
			d := min(r.W, r.H) / 2 * float32(i+1) / (float32(len(cols)) + 0.5)
			var ring ui.Path
			p.StrokePath(ring.Circle(cx, cy, d), 1, s.Palette.Border)
			turns := float64(len(cols) - i)
			if i%2 == 1 {
				turns = -turns
			}
			a := 2 * math.Pi * (float64(rnd(i, 1)) + k*turns)
			var dot ui.Path
			p.FillPath(dot.Circle(cx+d*float32(math.Cos(a)), cy+d*float32(math.Sin(a)), t.Space(1)), col)
		}
	})).Children(content)
}
