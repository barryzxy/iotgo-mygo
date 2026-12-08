package chart

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StackedBarsOptions tune a StackedBars.
type StackedBarsOptions = LineOptions

// StackedBars piles each series' bar per label.
func StackedBars(label string, labels []string, series []Series, at *int, o StackedBarsOptions) ui.Element {
	c := ui.Current()
	vals, names := table("StackedBars", label, labels, series)
	chosen("StackedBars", label, at, len(labels))
	picked := sel(at)
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	segs := mc.Stack(vals, mc.StackStandard)
	var ends []float64
	for _, ss := range segs {
		for _, sg := range ss {
			ends = append(ends, sg.Lo, sg.Hi)
		}
	}
	x := mc.NewBand(labels...).Padding(0.3, 0.15)
	y := mc.NewLinear(extent(ends...)).Nice(4)
	ticks := y.Ticks(4)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g := growth()
			area.Draw(grid(t, ticks))
			for i := range labels {
				for s, ss := range segs {
					tip := fmt.Sprintf("%s, %s: "+o.Format, labels[i], names[s], vals[s][i])
					mark(root, picked, i, static(x.Band(i)), grown(g, y, ss[i].Lo, ss[i].Hi), tone(t, s), tip, "StackedBars")
				}
			}
		})
		legend(names)
	})
}
