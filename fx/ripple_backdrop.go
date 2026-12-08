package fx

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RippleBackdrop expands rings from the center behind content.
func RippleBackdrop(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	const n = 4
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := phase(p, start, 4*time.Second)
		far := float32(math.Hypot(float64(r.W), float64(r.H))) / 2
		for i := range n {
			f := fract(k + float32(i)/n)
			var ring ui.Path
			p.StrokePath(ring.Circle(r.X+r.W/2, r.Y+r.H/2, f*far), t.Space(0.375), s.Palette.Accent.Alpha(0.4*(1-f)))
		}
	})).Children(content)
}
