package chart

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// GeoPoint is a longitude/latitude pair in degrees. Latitudes past ±85.05 are
// clamped for the draw: Web Mercator sends them to infinity, and the poles are
// never a useful choropleth band.
type GeoPoint struct{ Lon, Lat float64 }

// Polygon is an exterior ring of points followed by optional holes. Rings must not
// cross the antimeridian. The fill uses the even-odd rule, so holes cut through the
// exterior the same way an SVG does.
type Polygon struct{ Rings [][]GeoPoint }

// GeoRegion is one map area whose Value drives its shade. ID is stable (a country
// or subdivision code); Label is what the tooltip shows; Polygons may hold several
// disjoint parts (an archipelago, an exclave).
type GeoRegion struct {
	ID, Label string
	Value     float64
	Polygons  []Polygon
}

// ChoroplethOptions tune a Choropleth.
type ChoroplethOptions struct {
	// Height of the map; zero gives the default.
	Height float32
	// Format prints a region value; "%g" when empty.
	Format string
}

// maxMercatorLat is the Web Mercator cut-off where the projection stays finite.
const maxMercatorLat = 85.0511287798

// mercator projects a latitude to the Web Mercator y, in radians of the sphere.
func mercatorY(lat float64) float64 {
	if lat > maxMercatorLat {
		lat = maxMercatorLat
	} else if lat < -maxMercatorLat {
		lat = -maxMercatorLat
	}
	phi := lat * math.Pi / 180
	return math.Log(math.Tan(math.Pi/4 + phi/2))
}

// Choropleth fills map regions by value, low to high, on a Web Mercator
// fit to the given polygons. at is the picked region, or -1 for none;
// hovering tips its label and value; a click selects it.
func Choropleth(label string, regions []GeoRegion, at *int, o ChoroplethOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(regions) == 0 {
		panic("chart: Choropleth needs a label and regions")
	}
	def(&o.Format, "%g")
	chosen("Choropleth", label, at, len(regions))
	picked := sel(at)

	ids := make([]string, len(regions))
	vals := make([]float64, len(regions))
	// Project every ring once and take the bounds so the whole map fits the box.
	type pRing struct {
		region, poly, ring int
		pts                []ui.Point
	}
	var all []pRing
	var lonLo, lonHi, yLo, yHi = math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for ri, rg := range regions {
		if rg.ID == "" || rg.Label == "" {
			panic(fmt.Sprintf("chart: Choropleth %q regions need an id and a label", label))
		}
		if len(rg.Polygons) == 0 {
			panic(fmt.Sprintf("chart: Choropleth %q region %q needs polygons", label, rg.ID))
		}
		finite("Choropleth", label, rg.Value)
		ids[ri], vals[ri] = rg.ID, rg.Value
		for pi, pg := range rg.Polygons {
			for qi, ring := range pg.Rings {
				if len(ring) < 3 {
					panic(fmt.Sprintf("chart: Choropleth %q region %q rings need three points", label, rg.ID))
				}
				pts := make([]ui.Point, len(ring))
				for k, pt := range ring {
					x := pt.Lon * math.Pi / 180
					y := mercatorY(pt.Lat)
					pts[k] = ui.Point{X: float32(x), Y: float32(y)}
					lonLo, lonHi = min(lonLo, x), max(lonHi, x)
					yLo, yHi = min(yLo, y), max(yHi, y)
				}
				all = append(all, pRing{ri, pi, qi, pts})
			}
		}
	}
	named("Choropleth", label, ids)
	if math.IsInf(lonLo, 0) { // only possible when every ring was rejected above
		panic(fmt.Sprintf("chart: Choropleth %q has no plottable points", label))
	}
	lo, hi := mc.Extent(vals...)
	if hi == lo {
		hi = lo + 1
	}
	// Group flat rings back per region for the fill and the hit-test.
	regs := make([][][][]ui.Point, len(regions)) // region → polygon → ring
	for _, pr := range all {
		for len(regs[pr.region]) <= pr.poly {
			regs[pr.region] = append(regs[pr.region], nil)
		}
		for len(regs[pr.region][pr.poly]) <= pr.ring {
			regs[pr.region][pr.poly] = append(regs[pr.region][pr.poly], nil)
		}
		regs[pr.region][pr.poly][pr.ring] = pr.pts
	}

	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	spanX := max(lonHi-lonLo, 1e-9)
	spanY := max(yHi-yLo, 1e-9)
	root.Children(func() {
		plot(label, mc.Axes{}, o.Height, func(area ui.Element) {
			g := grow()
			// A uniform scale with a margin, centred: the map keeps its aspect.
			// hot is the hovered region, which the pointer moves below; the
			// draw reads it alongside the pick, so both wake a repaint.
			hot := ui.NewSignal(-1)
			area.Draw(kit.Inside(t.Space(1), func(p *ui.Painter, r ui.Rect) {
				at := picked.Get()
				scale := min(float64(r.W)/spanX, float64(r.H)/spanY)
				offX := r.X + float32((float64(r.W)-spanX*scale)/2)
				offY := r.Y + float32((float64(r.H)-spanY*scale)/2)
				toScreen := func(pt ui.Point) (float32, float32) {
					return offX + (pt.X-float32(lonLo))*float32(scale),
						offY - (pt.Y-float32(yLo))*float32(scale) // mercator y grows up
				}
				// Regions in value order so a small high-value area is not lost
				// under a large low-value neighbour.
				order := make([]int, len(regs))
				for i := range order {
					order[i] = i
				}
				sortByVal(order, vals)
				for _, ri := range order {
					k := (vals[ri] - lo) / (hi - lo)
					ink := t.Accent.Mix(t.Surface, float32(0.85*(1-k)))
					alpha := float32(0.35 + 0.65*k)
					if at >= 0 && at != ri {
						alpha *= 0.45
					}
					var path ui.Path
					for _, poly := range regs[ri] {
						for _, ring := range poly {
							sx, sy := toScreen(ring[0])
							path.MoveTo(sx, sy)
							for _, pt := range ring[1:] {
								sx, sy := toScreen(pt)
								path.LineTo(sx, sy)
							}
							path.Close()
						}
					}
					path.FillRule(ui.EvenOdd)
					p.FillPath(&path, ink.Alpha(alpha*g))
					// Hairline seams, brightest on the chosen region.
					stroke := s.Palette.Background.Alpha(0.5 * g)
					if at == ri || hot.Peek() == ri {
						stroke = s.Palette.Text.Alpha(0.8 * g)
					}
					p.StrokePath(&path, 1, stroke)
				}
			}))
			// Hit-test in mercator space, independent of the scale above: the
			// pointer moves hot, the click picks it, and the tip binds to the
			// hovered region.
			hit := func(x, y float32) int {
				return hitRegion(regs, x, y, lonLo, yLo, spanX, spanY, area)
			}
			area.OnPointerMove(func(x, y float32) {
				if ri := hit(x, y); ri != hot.Peek() {
					hot.Set(ri)
				}
			})
			area.OnHover(func(in bool) {
				if !in {
					hot.Set(-1)
				}
			})
			area.OnClick(func() {
				if ri := hot.Peek(); ri >= 0 {
					choose(root, picked, ri, "Choropleth")
				}
			})
			area.Tooltip(func() string {
				if ri := hot.Get(); ri >= 0 {
					return fmt.Sprintf("%s: ", regions[ri].Label) + fmt.Sprintf(o.Format, regions[ri].Value)
				}
				return label
			})
			// A paint-time read wakes no signal, so an effect carries the hover
			// into the map's repaints.
			ui.Effect(func() { hot.Get(); area.Repaint() })
		})
		legendScale(lo, hi, o.Format)
	})
	return root
}

// sortByVal orders indices by ascending value (a tiny insertion sort keeps it stable).
func sortByVal(order []int, vals []float64) {
	for i := 1; i < len(order); i++ {
		for j := i; j > 0 && vals[order[j]] < vals[order[j-1]]; j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
}

// hitRegion returns the region under the pointer, or -1. The point is mapped back
// into mercator space with the same uniform scale the draw used, then tested with
// the even-odd rule so holes reject the point.
func hitRegion(regs [][][][]ui.Point, px, py float32, lonLo, yLo float64, spanX, spanY float64, area ui.Element) int {
	r := area.Bounds()
	scale := min(float64(r.W)/spanX, float64(r.H)/spanY)
	offX := r.X + float32((float64(r.W)-spanX*scale)/2)
	offY := r.Y + float32((float64(r.H)-spanY*scale)/2)
	mx := float64((px-offX)/float32(scale)) + lonLo
	my := float64((offY-py)/float32(scale)) + yLo
	// Regions are scanned largest-value last so the same layering wins the hit.
	for ri := len(regs) - 1; ri >= 0; ri-- {
		inside := false
		for _, poly := range regs[ri] {
			for _, ring := range poly {
				if pointInRing(mx, my, ring) {
					inside = !inside
				}
			}
		}
		if inside {
			return ri
		}
	}
	return -1
}

// pointInRing is a ray-crossing test against one closed mercator ring.
func pointInRing(x, y float64, ring []ui.Point) bool {
	in := false
	for i, j := 0, len(ring)-1; i < len(ring); j, i = i, i+1 {
		xi, yi := float64(ring[i].X), float64(ring[i].Y)
		xj, yj := float64(ring[j].X), float64(ring[j].Y)
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			in = !in
		}
	}
	return in
}

// legendScale is a bar from the low to the high value, so the shading reads.
func legendScale(lo, hi float64, format string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(2))).Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: t.Accent.Mix(t.Surface, 0.85), At: 0}, {Color: s.Palette.Accent, At: 1},
			}}, 0)
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(fmt.Sprintf(format, lo)).Style(s.FontSize(t.Rem(0.7)), s.NoWrap(true))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(fmt.Sprintf(format, hi)).Style(s.FontSize(t.Rem(0.7)), s.NoWrap(true))
	})
}
