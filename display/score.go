package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScoreOptions tune a Score.
type ScoreOptions struct {
	// Max is the full ring; zero is 100.
	Max float64
}

// Score draws a number ring to its value.
func Score(value float64, o ScoreOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 100
	}
	if !finite(value) || !finite(o.Max) || o.Max <= 0 || value < 0 || value > o.Max {
		panic("display: Score value must fit Max")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(t.Space(16)), s.Height(t.Space(16)))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	shown := root.AnimateTo("score", float32(value/o.Max), ui.Snappy)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := (r.W - t.Space(1)) / 2
		ring := (&ui.Path{}).Circle(r.X+r.W/2, r.Y+r.H/2, radius)
		p.StrokePath(ring, t.Space(0.5), s.Palette.Border)
		if shown > 0 {
			p.StrokePath(ring.Trim(0, shown), t.Space(0.5), s.Palette.Accent)
		}
	})
	return root.Children(func() { kit.Numeric(formatNumber(value)).Style(s.FontWeight(s.Bold)) })
}
