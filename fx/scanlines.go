package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Scanlines rolls faint lines and a band down over content.
func Scanlines(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	gap := t.Space(1)
	return root.Children(content).DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		k := phase(p, start, 4*time.Second)
		for y := r.Y - gap + fract(8*k)*gap; y < r.Y+r.H; y += gap {
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, s.Palette.Text.Alpha(0.08), 0)
		}
		band := r.H / 5
		g := ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{at(s.Palette.Text.Alpha(0), 0), at(s.Palette.Text.Alpha(0.06), 0.5),
			at(s.Palette.Text.Alpha(0), 1)}}
		p.FillGradient(ui.Rect{X: r.X, Y: r.Y - band + (r.H+band)*k, W: r.W, H: band}, g, 0)
	}))
}
