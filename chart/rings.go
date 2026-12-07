package chart

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// RingsOptions tune a Rings; Format takes a percent.
type RingsOptions = PieOptions

// Rings draws progress rings; vs run 0 to 1.
func Rings(label string, names []string, vs []float64, at *int, o RingsOptions) ui.Element {
	c := ui.Current()
	values("Rings", label, names, vs)
	for _, v := range vs {
		if v < 0 || v > 1 {
			panic(fmt.Sprintf("chart: Rings %q values must run 0 to 1", label))
		}
	}
	chosen("Rings", label, at, len(names))
	picked := sel(at)
	def(&o.Format, "%.0f%%")
	t := c.Theme()
	size := side("Rings", label, o.Size, t.Space(56))
	outer := size/2 - t.Space(1)
	width := outer * 0.7 / float32(len(vs))
	ring := func(i int) (float32, float32) {
		hi := outer - width*float32(i)
		return hi - width*0.78, hi
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(3)), s.Align(s.Center))
	return root.Children(func() {
		shown := springs("v", vs)
		arc := func(i int, g float32) float64 { return 2 * math.Pi * shown[i] * float64(g) }
		wheel{label: label, comp: "Rings", n: len(vs), size: size,
			hit: func(x, y, g float32) int {
				d := radius(x, y)
				for i := range vs {
					if lo, hi := ring(i); d >= lo && d <= hi && turn(x, y) <= arc(i, g) {
						return i
					}
				}
				return -1
			},
			describe: func(i int) string { return names[i] + ": " + fmt.Sprintf(o.Format, 100*vs[i]) },
			draw: func(p *ui.Painter, r ui.Rect, hot int, g float32) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				for i := range vs {
					lo, hi := ring(i)
					ink := tone(t, i)
					p.FillPath(mc.Sector(cx, cy, lo, hi, mc.Slice{End: 2 * math.Pi}), ink.Alpha(0.15))
					if picked.Get() >= 0 && picked.Get() != i {
						ink = ink.Alpha(0.4)
					}
					if i == hot {
						ink = ink.Mix(t.Text, 0.15)
					}
					p.FillPath(mc.Sector(cx, cy, lo, hi, mc.Slice{End: arc(i, g)}), ink)
				}
			},
		}.build(root, picked, nil)
		legend(names)
	})
}
