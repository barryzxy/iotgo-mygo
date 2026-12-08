package fx

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DotGlobe turns a sphere of dots behind content.
func DotGlobe(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	const n = 160
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		turn := 2 * math.Pi * float64(phase(p, start, 20*time.Second))
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)*0.4
		for i := range n {
			// A Fibonacci lattice spreads points evenly.
			y := 1 - 2*(float64(i)+0.5)/n
			ring, a := math.Sqrt(1-y*y), 2.39996*float64(i)+turn
			x, z := ring*math.Cos(a), ring*math.Sin(a)
			near := float32(z+1) / 2
			var dot ui.Path
			p.FillPath(dot.Circle(cx+rad*float32(x), cy+rad*float32(y), t.Space(0.25)+t.Space(0.25)*near),
				s.Palette.Accent.Alpha(0.15+0.6*near))
		}
	})).Children(content)
}
