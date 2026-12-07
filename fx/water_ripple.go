package fx

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaterRipple expands a ring from each click over content.
func WaterRipple(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := c.Theme()
	const life = 800 * time.Millisecond
	list, now := taps(root, "WaterRipple", sound.Drop, life), c.Now()
	return root.Children(content).DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		for _, tp := range list {
			k := float32(now.Sub(tp.at)) / float32(life)
			x, y := r.X+tp.x, r.Y+tp.y
			var ring ui.Path
			p.StrokePath(ring.Circle(x, y, t.Space(16)*(1-(1-k)*(1-k))), t.Space(0.5), s.Palette.Accent.Alpha(0.6*(1-k)))
		}
	}))
}
