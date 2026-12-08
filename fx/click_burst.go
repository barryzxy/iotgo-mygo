package fx

import (
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// ClickBurst bursts particles from each click over content.
func ClickBurst(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	const life = 600 * time.Millisecond
	cols := palette(t)
	const n = 12
	list := ui.NewSignalFunc[[]tap](nil, nil)
	stamp := func(x, y float32) {
		if c.Preferences().ReduceMotion {
			return
		}
		now := c.Now()
		keep := fading(list.Peek(), now, life)
		next := append(slices.Clone(keep), tap{x: x, y: y, at: now})
		list.Set(next)
		sound.Play(sound.Pop)
		kit.Log("ClickBurst", "tap", "count", len(next))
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
			out := t.Space(10) * (1 - (1-k)*(1-k)*(1-k))
			for j := range n {
				a := 2 * math.Pi * (float64(j)/n + 0.04*float64(rnd(j, 1)))
				var dot ui.Path
				p.FillPath(dot.Circle(x+out*float32(math.Cos(a)), y+out*float32(math.Sin(a)), t.Space(0.75)*(1-k)),
					cols[j%len(cols)].Alpha(1-k))
			}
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
