package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ParallelOptions tune a Parallel.
type ParallelOptions = LineOptions

// Parallel draws rows across their own scaled axes.
func Parallel(label string, axes []string, rows []Series, at *int, o ParallelOptions) ui.Element {
	c := ui.Current()
	vals, names := table("Parallel", label, axes, rows)
	chosen("Parallel", label, at, len(rows))
	def(&o.Format, "%g")
	t := c.Theme()
	scales := make([]mc.Linear, len(axes))
	for a := range axes {
		col := make([]float64, len(rows))
		for s := range rows {
			col[s] = vals[s][a]
		}
		lo, hi := mc.Extent(col...)
		if hi == lo {
			lo, hi = lo-1, hi+1
		}
		scales[a] = mc.NewLinear(lo, hi)
	}
	// Inset keeps ends clear of the axis labels.
	place := func(a int, v float64) float32 { return 0.08 + 0.84*scales[a].At(v) }
	x := mc.NewBand(axes...)
	xs := make([]float32, len(axes))
	for a := range axes {
		xs[a] = x.At(a)
	}
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	return root.Children(func() {
		plot(label, mc.Axes{Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g := grow(area)
			aims, ys := make([][]float32, len(rows)), make([][]float32, len(rows))
			for s := range rows {
				for a, v := range vals[s] {
					aims[s] = append(aims[s], place(a, v))
				}
				ys[s] = eased(area, fmt.Sprint("v", s), aims[s])
			}
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				for _, xx := range xs {
					p.Line(mc.X(r, xx), r.Y, mc.X(r, xx), r.Y+r.H, 1, style.Palette.Border)
				}
				for s := range ys {
					ink := tone(t, s)
					if *at >= 0 && *at != s {
						ink = ink.Alpha(0.2)
					}
					// TODO(mygo 1.0): .Trim is not in 1.0: see docs/ui/migration.md
					p.StrokePath(mc.Line(r, xs, ys[s], mc.CurveLinear).Trim(0, g), 2, ink)
				}
			}))
			for a := range axes {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fmt.Sprint("max.", a))
				mc.Anchor(xs[a], 1, style.Center, style.Start, func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(f(scales[a].Hi)).Style(style.NoWrap(true), style.FontSize(t.Rem(0.65)))
				})
			}
			for s := range rows {
				for a := range axes {
					c.Key(fmt.Sprint(s, ".", a))
					tip := fmt.Sprintf("%s, %s: %s", names[s], axes[a], f(vals[s][a]))
					dot(root, at, s, xs[a], aims[s][a], t.Space(2.5)*g, tone(t, s), tip, "Parallel")
				}
			}
		})
		legend(names)
	})
}
