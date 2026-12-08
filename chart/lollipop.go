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
	t := ui.Untrack(c.Theme)
	x := mc.NewBand(labels...)
	y := mc.NewLinear(extent(vs...)).Nice(4)
	ticks := y.Ticks(4)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g, ramp := growth(), rampOf()
			base := y.At(0)
			aims := make([]float32, len(vs))
			for i, v := range vs {
				aims[i] = y.At(v)
			}
			shown := eased("v", aims)
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				e := ramp(p)
				grid(t, ticks)(p, r)
				for i, f := range shown {
					mid := mc.X(r, x.At(i))
					p.Line(mid, mc.Y(r, base), mid, mc.Y(r, base+(f-base)*e), 2, tone(t, 0).Alpha(0.5))
				}
			}))
			for i, v := range vs {
				tip := labels[i] + ": " + fmt.Sprintf(o.Format, v)
				lift := func() float32 { return y.At(v * float64(g.Get())) }
				dot(root, picked, i, num(x.At(i)), lift, num(t.Space(3.5)), tone(t, 0), tip, "Lollipop")
			}
		})
	})
}
