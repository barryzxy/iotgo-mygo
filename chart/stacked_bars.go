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
	def(&o.Format, "%g")
	t := c.Theme()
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
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g := float64(grow(area))
			area.Draw(grid(t, ticks))
			for i := range labels {
				for s, ss := range segs {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(fmt.Sprint(i, "/", s))
					tip := fmt.Sprintf("%s, %s: "+o.Format, labels[i], names[s], vals[s][i])
					mark(root, at, i, x.Band(i), y.Span(ss[i].Lo*g, ss[i].Hi*g), tone(t, s), tip, "StackedBars")
				}
			}
		})
		legend(names)
	})
}
