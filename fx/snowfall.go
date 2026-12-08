package fx

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Snowfall drops swaying flakes behind content.
func Snowfall(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	const n = 50
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := phase(p, start, 12*time.Second)
		for i := range n {
			fall := float32(1 + int(rnd(i, 1)*3))
			y := fract(rnd(i, 2) + fall*k)
			sway := t.Space(2) * float32(math.Sin(2*math.Pi*float64(2*fall*k+rnd(i, 3))))
			var flake ui.Path
			p.FillPath(flake.Circle(r.X+rnd(i, 4)*r.W+sway, r.Y+y*r.H, t.Space(0.5)+t.Space(0.75)*rnd(i, 5)),
				s.Palette.TextMuted.Alpha(0.5))
		}
	})).Children(content)
}
