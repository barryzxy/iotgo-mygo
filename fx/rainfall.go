package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rainfall drops slanted streaks behind content.
func Rainfall(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	long := t.Space(4)
	const n, slant = 60, 0.25
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := phase(p, start, 3*time.Second)
		for i := range n {
			fall := float32(1 + int(rnd(i, 1)*2))
			y := r.Y - long + fract(rnd(i, 2)+fall*k)*(r.H+long)
			x := r.X + rnd(i, 3)*(r.W+r.H*slant) - (y-r.Y)*slant
			segment(p, x, y, x-long*slant, y+long, 1, s.Palette.Accent.Alpha(0.35))
		}
	})).Children(content)
}
