package chart

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// HBarsOptions tune an HBars.
type HBarsOptions = LineOptions

// HBars draws horizontal bars, the first on top.
func HBars(label string, labels []string, vs []float64, at *int, o HBarsOptions) ui.Element {
	values("HBars", label, labels, vs)
	chosen("HBars", label, at, len(labels))
	picked := sel(at)
	def(&o.Format, "%g")

	up := slices.Clone(labels)
	slices.Reverse(up)
	y := mc.NewBand(up...).Padding(0.3, 0.15)
	x := mc.NewLinear(extent(vs...)).Nice(4)
	ticks := x.Ticks(4)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Left: y.Ticks(), Bottom: ticks}, o.Height, func(area ui.Element) {
			g := growth()
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				for _, tick := range ticks {
					p.Line(mc.X(r, tick.At), r.Y, mc.X(r, tick.At), r.Y+r.H, 1, s.Palette.Border)
				}
			}))
			for i, v := range vs {
				mark(root, picked, i, risen(g, x, v), static(y.Band(len(vs)-1-i)), s.Palette.Accent, labels[i]+": "+fmt.Sprintf(o.Format, v), "HBars").Key(i)
			}
		})
	})
}
