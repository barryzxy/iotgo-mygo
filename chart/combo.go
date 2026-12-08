package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ComboOptions tune a Combo.
type ComboOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints bars, Line the line; "%g" default.
	Format, Line string
}

// Combo draws bars left, a line right.
func Combo(label string, labels []string, bars, line Series, at *int, o ComboOptions) ui.Element {
	c := ui.Current()
	values("Combo", label, labels, bars.Values)
	values("Combo", label, labels, line.Values)
	named("Combo", label, []string{bars.Name, line.Name})
	chosen("Combo", label, at, len(labels))
	picked := sel(at)
	def(&o.Format, "%g")
	def(&o.Line, "%g")
	t := ui.Untrack(c.Theme)
	x := mc.NewBand(labels...).Padding(0.3, 0.15)
	yb := mc.NewLinear(extent(bars.Values...)).Nice(4)
	yl := mc.NewLinear(extent(line.Values...)).Nice(4)
	ticks := yb.Ticks(4)
	xs := make([]float32, len(labels))
	for i := range labels {
		xs[i] = x.At(i)
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Right: yl.Ticks(4), Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g, ramp := growth(), rampOf()
			area.Draw(grid(t, ticks))
			aim := make([]float32, len(labels))
			for i, v := range bars.Values {
				aim[i] = yl.At(line.Values[i])
				tip := fmt.Sprintf("%s: %s "+o.Format+", %s "+o.Line, labels[i], bars.Name, v, line.Name, line.Values[i])
				mark(root, picked, i, static(x.Band(i)), risen(g, yb, v), tone(t, 0), tip, "Combo").Key(fmt.Sprint("bar.", i))
				dot(root, picked, i, num(xs[i]), num(aim[i]), growBy(g, t.Space(3)), tone(t, 1), tip, "Combo").Key(fmt.Sprint("dot.", i))
			}
			ys := eased("line", aim)
			area.DrawOver(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				p.StrokePath(mc.Line(r, xs, ys, mc.CurveMonotone).Trim(0, ramp(p)), 2, tone(t, 1))
			}))
		})
		legend([]string{bars.Name, line.Name})
	})
}
