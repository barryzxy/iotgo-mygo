package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Grain flickers faint dither dots over content.
func Grain(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	cell, dot := t.Space(3), t.Space(0.5)
	return root.Children(content).DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		seed := uint32(48 * phase(p, start, 4*time.Second))
		n := int(r.W * r.H / (cell * cell))
		for i := range n {
			x, y := r.X+rnd(i, seed)*r.W, r.Y+rnd(i, seed+100)*r.H
			p.Fill(ui.Rect{X: x, Y: y, W: dot, H: dot}, s.Palette.Text.Alpha(0.15), 0)
		}
	}))
}
