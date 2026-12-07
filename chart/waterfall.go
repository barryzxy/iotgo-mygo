package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// WaterfallOptions tune a Waterfall.
type WaterfallOptions struct {
	Height float32
	// Format prints a value; Total names the last bar.
	Format, Total string
}

// Waterfall steps up and down to a total.
func Waterfall(label string, labels []string, deltas []float64, at *int, o WaterfallOptions) ui.Element {
	c := ui.Current()
	values("Waterfall", label, labels, deltas)
	def(&o.Total, "Total")
	def(&o.Format, "%+g")
	all := append(append([]string(nil), labels...), o.Total)
	named("Waterfall", label, all)
	chosen("Waterfall", label, at, len(all))
	picked := sel(at)
	t := c.Theme()
	ends := []float64{0}
	run := 0.0
	for _, d := range deltas {
		run += d
		ends = append(ends, run)
	}
	x := mc.NewBand(all...).Padding(0.3, 0.15)
	y := mc.NewLinear(extent(ends...)).Nice(4)
	ticks := y.Ticks(4)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g := float64(grow())
			area.Draw(grid(t, ticks))
			for i, d := range deltas {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				ink := s.Palette.Success
				if d < 0 {
					ink = s.Palette.Danger
				}
				from := ends[i]
				tip := labels[i] + ": " + fmt.Sprintf(o.Format, d)
				mark(root, picked, i, x.Band(i), y.Span(from, from+d*g), ink, tip, "Waterfall")
			}
			mark(root, picked, len(deltas), x.Band(len(deltas)), y.Span(0, run*g), s.Palette.Accent, fmt.Sprintf("%s: "+o.Format, o.Total, run), "Waterfall").Key("total")
		})
	})
}
