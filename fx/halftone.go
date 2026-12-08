package fx

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Halftone sizes grid dots by a turning gradient behind content.
func Halftone(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	step := t.Space(3)
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		turn := 2 * math.Pi * float64(phase(p, start, 16*time.Second))
		dx, dy := float32(math.Cos(turn)), float32(math.Sin(turn))
		for y := r.Y + step/2; y < r.Y+r.H; y += step {
			for x := r.X + step/2; x < r.X+r.W; x += step {
				f := 0.5 + 0.7*((x-r.X)/r.W-0.5)*dx + 0.7*((y-r.Y)/r.H-0.5)*dy
				if f = min(max(f, 0), 1); f > 0 {
					var dot ui.Path
					p.FillPath(dot.Circle(x, y, step*0.45*f), s.Palette.Accent.Alpha(0.3))
				}
			}
		}
	})).Children(content)
}
