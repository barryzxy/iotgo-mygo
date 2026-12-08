package chart

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// HeatmapOptions tune a Heatmap.
type HeatmapOptions = LineOptions

// Heatmap shades cells by value; at counts row-major.
func Heatmap(label string, rows, cols []string, vs [][]float64, at *int, o HeatmapOptions) ui.Element {
	named("Heatmap", label, rows)
	named("Heatmap", label, cols)
	if len(vs) != len(rows) {
		panic(fmt.Sprintf("chart: Heatmap %q needs a value row per row", label))
	}
	var all []float64
	for _, r := range vs {
		if len(r) != len(cols) {
			panic(fmt.Sprintf("chart: Heatmap %q rows need a value per column", label))
		}
		all = append(all, r...)
	}
	finite("Heatmap", label, all...)
	chosen("Heatmap", label, at, len(rows)*len(cols))
	picked := sel(at)
	def(&o.Format, "%g")

	lo, hi := mc.Extent(all...)
	up := slices.Clone(rows)
	slices.Reverse(up)
	x := mc.NewBand(cols...).Padding(0.06, 0)
	y := mc.NewBand(up...).Padding(0.06, 0)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Left: y.Ticks(), Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g := growth()
			for r, row := range vs {
				for col, v := range row {
					i := r*len(cols) + col
					k := float32(0.5)
					if hi > lo {
						k = float32((v - lo) / (hi - lo))
					}
					tip := fmt.Sprintf("%s, %s: "+o.Format, rows[r], cols[col], v)
					// The cell's ink is its value, so the growth rides the cell's
					// opacity instead of its color: multiplying the alpha by g and
					// fading the box by g land on the same pixels.
					mark(root, picked, i, static(x.Band(col)), static(y.Band(len(rows)-1-r)), s.Palette.Accent.Alpha(0.08+0.85*k), tip, "Heatmap").
						Style(s.Opacity(func() float32 { return g.Get() }))
				}
			}
		})
	})
}
