package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// LollipopOptions tune a Lollipop.
type LollipopOptions = LineOptions

// Lollipop draws a stem up to a dot per label.
func Lollipop(label string, labels []string, vs []float64, at *int, o LollipopOptions) ui.Element {
	c := ui.Current()
	values("Lollipop", label, labels, vs)
	chosen("Lollipop", label, at, len(labels))
	picked := sel(at)
	def(&o.Format, "%g")
	t := c.Theme()
	x := mc.NewBand(labels...)
	y := mc.NewLinear(extent(vs...)).Nice(4)
	ticks := y.Ticks(4)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g := float64(grow())
			base := y.At(0)
			aims := make([]float32, len(vs))
			for i, v := range vs {
				aims[i] = y.At(v)
			}
			shown := eased("v", aims)
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				grid(t, ticks)(p, r)
				for i, f := range shown {
					mid := mc.X(r, x.At(i))
					p.Line(mid, mc.Y(r, base), mid, mc.Y(r, base+(f-base)*float32(g)), 2, tone(t, 0).Alpha(0.5))
				}
			}))
			for i, v := range vs {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				tip := labels[i] + ": " + fmt.Sprintf(o.Format, v)
				dot(root, picked, i, x.At(i), y.At(v*g), t.Space(3.5), tone(t, 0), tip, "Lollipop")
			}
		})
	})
}
