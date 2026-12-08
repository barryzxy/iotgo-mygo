package fx

import (
	"slices"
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
	t := ui.Untrack(c.Theme)
	const life = 800 * time.Millisecond
	list := ui.NewSignalFunc[[]tap](nil, nil)
	stamp := func(x, y float32) {
		if c.Preferences().ReduceMotion {
			return
		}
		now := c.Now()
		keep := fading(list.Peek(), now, life)
		next := append(slices.Clone(keep), tap{x: x, y: y, at: now})
		list.Set(next)
		sound.Play(sound.Drop)
		kit.Log("WaterRipple", "tap", "count", len(next))
	}
	reader := func(p *ui.Painter) []tap {
		keep := fading(list.Peek(), p.Now(), life)
		if len(keep) > 0 {
			p.AnimationFrame()
		}
		return keep
	}
	face := root.Label("fx-face").Children(content).DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		for _, tp := range reader(p) {
			k := float32(p.Now().Sub(tp.at)) / float32(life)
			x, y := r.X+tp.x, r.Y+tp.y
			var ring ui.Path
			p.StrokePath(ring.Circle(x, y, t.Space(16)*(1-(1-k)*(1-k))), t.Space(0.5), s.Palette.Accent.Alpha(0.6*(1-k)))
		}
	}))
	face.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			stamp(ev.X, ev.Y)
			face.Repaint()
		}
	})
	return face
}
