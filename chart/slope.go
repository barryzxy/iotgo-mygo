package chart

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// SlopeOptions tune a Slope.
type SlopeOptions = LineOptions

// Slope joins each name's values across two columns.
func Slope(label string, names []string, from, to Series, at *int, o SlopeOptions) ui.Element {
	c := ui.Current()
	vals, cols := table("Slope", label, names, []Series{from, to})
	chosen("Slope", label, at, len(names))
	def(&o.Format, "%g")
	t := c.Theme()
	lo, hi := mc.Extent(append(slices.Clone(vals[0]), vals[1]...)...)
	if hi == lo {
		hi = lo + 1
	}
	y := mc.NewLinear(lo, hi).Nice(4)
	ticks := y.Ticks(4)
	xs := [2]float32{0.15, 0.85}
	bottom := []mc.Tick{{At: xs[0], Label: cols[0]}, {At: xs[1], Label: cols[1]}}
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	root := ui.Column().Style(style.Width(style.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: bottom}, o.Height, func(area ui.Element) {
			g := grow(area)
			aims := [2][]float32{}
			for s := range aims {
				for _, v := range vals[s] {
					aims[s] = append(aims[s], y.At(v))
				}
			}
			a, b := eased(area, "a", aims[0]), eased(area, "b", aims[1])
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				grid(t, ticks)(p, r)
				for _, x := range xs {
					p.Line(mc.X(r, x), r.Y, mc.X(r, x), r.Y+r.H, 1, style.Palette.Border)
				}
				for i := range a {
					ink := style.Palette.TextMuted
					switch {
					case vals[1][i] > vals[0][i]:
						ink = style.Palette.Success
					case vals[1][i] < vals[0][i]:
						ink = style.Palette.Danger
					}
					if *at >= 0 && *at != i {
						ink = ink.Alpha(0.3)
					}
					var line ui.Path
					line.MoveTo(mc.X(r, xs[0]), mc.Y(r, a[i])).LineTo(mc.X(r, xs[1]), mc.Y(r, b[i]))
					p.StrokePath(line.Trim(0, g), 2, ink)
				}
			}))
			for i, n := range names {
				tip := fmt.Sprintf("%s: %s %s, %s %s", n, cols[0], f(vals[0][i]), cols[1], f(vals[1][i]))
				for s := range 2 {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(fmt.Sprint(s, ".", i))
					dot(root, at, i, xs[s], aims[s][i], t.Space(3), tone(t, 0), tip, "Slope")
				}
				c.Key(fmt.Sprint("name.", i))
				mc.Anchor(xs[1], aims[1][i], style.Start, style.Center, func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Margin(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(n).Style(style.NoWrap(true), style.FontSize(t.Rem(0.75)), style.Margin(0, 0, 0, t.Space(2.5))).Style(ui.LiveOpacity(g))
				}).Transition(spring)
			}
		})
	})
}
