package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShimmerSurface passes a slow sheen over a surface behind content.
func ShimmerSurface(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := c.Theme()
	k := phase(root, 4*time.Second)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	return root.Style(s.Background(s.Palette.Surface)).Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		w := r.W / 2
		g := ui.LinearGradient{Angle: 110, Stops: []ui.GradientStop{at(s.Palette.AccentText.Alpha(0), 0),
			at(s.Palette.AccentText.Alpha(0.35), 0.5), at(s.Palette.AccentText.Alpha(0), 1)}}
		p.FillGradient(ui.Rect{X: r.X - w + (r.W+2*w)*k, Y: r.Y, W: w, H: r.H}, g, 0)
	})).Children(content)
}
