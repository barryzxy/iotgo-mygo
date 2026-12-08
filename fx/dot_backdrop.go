package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DotBackdrop draws a dot grid drifting behind content.
func DotBackdrop(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	cell, rad := t.Space(5), t.Space(0.375)
	start := mounted()
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		off := cell * phase(p, start, 10*time.Second)
		for y := r.Y - cell + off; y < r.Y+r.H+cell; y += cell {
			for x := r.X - cell + off; x < r.X+r.W+cell; x += cell {
				var dot ui.Path
				p.FillPath(dot.Circle(x, y, rad), s.Palette.TextMuted.Alpha(0.35))
			}
		}
	})).Children(content)
}
