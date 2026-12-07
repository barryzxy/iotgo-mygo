package motion

import (
	s "github.com/egoist/mygo/style"

	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// WaveText bobs the letters of text in a travelling wave.
func WaveText(text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("motion: WaveText needs text")
	}
	gs, w, h := letters(text)
	amp, rm := c.Theme().Space(1), still()
	root := ui.Box().Style(s.Width(w), s.Height(h+2*amp)).Role(ui.RoleText).Label(text)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	start := ui.Local(root, "start", func() time.Time { return c.Now() })
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		phase := p.Now().Sub(*start).Seconds() / 1.2
		for i, g := range gs {
			var dy float32
			if !rm {
				dy = -amp * float32(math.Sin(2*math.Pi*(phase-float64(i)*0.08)))
			}
			p.RichText(r.X+g.x, r.Y+amp+dy, 0, g.span)
		}
		if !rm {
			p.AnimationFrame()
		}
	})
}
