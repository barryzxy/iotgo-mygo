package fx

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LightRays fans swaying rays from the top left behind content.
func LightRays(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	const n = 7
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := float64(phase(p, start, 8*time.Second))
		far := float32(math.Hypot(float64(r.W), float64(r.H)))
		for i := range n {
			mid := (10 + 70*float64(i)/(n-1) + 3*math.Sin(2*math.Pi*(k+float64(i)/n))) * math.Pi / 180
			const half = 3 * math.Pi / 180
			a := 0.08 + 0.06*float32(math.Sin(2*math.Pi*(2*k+float64(rnd(i, 1)))))
			var ray ui.Path
			ray.MoveTo(r.X, r.Y).
				LineTo(r.X+far*float32(math.Cos(mid-half)), r.Y+far*float32(math.Sin(mid-half))).
				LineTo(r.X+far*float32(math.Cos(mid+half)), r.Y+far*float32(math.Sin(mid+half)))
			p.FillPathGradient(ray.Close(), ui.LinearGradient{From: s.Palette.Accent.Alpha(a), To: s.Palette.Accent.Alpha(0), Angle: 135})
		}
	})).Children(content)
}
