package motion

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaveText bobs the letters of text in a travelling wave.
func WaveText(text string) ui.Element {
	if text == "" {
		panic("motion: WaveText needs text")
	}
	gs, w, h := letters(text)
	amp := ui.Untrack(ui.Current().Theme).Space(1)
	start := ui.NewSignal(ui.Current().Now())
	return ui.Box().Style(s.Width(w), s.Height(h+2*amp)).Role(ui.RoleText).Label(text).Draw(func(p *ui.Painter, r ui.Rect) {
		if prefersStill() {
			for _, g := range gs {
				p.RichText(r.X+g.x, r.Y+amp, 0, g.span)
			}
			return
		}
		phase := p.Now().Sub(start.Peek()).Seconds() / 1.2
		for i, g := range gs {
			dy := -amp * float32(math.Sin(2*math.Pi*(phase-float64(i)*0.08)))
			p.RichText(r.X+g.x, r.Y+amp+dy, 0, g.span)
		}
		p.AnimationFrame()
	})
}
