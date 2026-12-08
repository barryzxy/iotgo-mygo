package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GridBackdrop draws faint grid lines drifting behind content.
func GridBackdrop(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	cell := t.Space(6)
	start := mounted()
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		off := cell * phase(p, start, 8*time.Second)
		for x := r.X - cell + off; x < r.X+r.W; x += cell {
			p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.Border)
		}
		for y := r.Y - cell + off; y < r.Y+r.H; y += cell {
			p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border)
		}
	})).Children(content)
}
