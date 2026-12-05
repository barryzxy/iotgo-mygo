package chart

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// square is a closed mercator-ish ring of an axis-aligned box, used to check the
// even-odd fill/hit rule without any projection math.
func square(x0, y0, x1, y1 float64) []ui.Point {
	return []ui.Point{{X: float32(x0), Y: float32(y0)}, {X: float32(x1), Y: float32(y0)}, {X: float32(x1), Y: float32(y1)}, {X: float32(x0), Y: float32(y1)}}
}

// TestPointInRing checks the ray-crossing rule, the fragile core of picking:
// a point inside counts once, one in a hole flips back out, one outside
// never lands.
func TestPointInRing(t *testing.T) {
	outer := square(0, 0, 10, 10)
	if !pointInRing(5, 5, outer) {
		t.Error("center of the box reads outside")
	}
	if pointInRing(-1, 5, outer) || pointInRing(11, 5, outer) {
		t.Error("a point past the edge reads inside")
	}
}

// TestHitRegionEvenOdd checks a region with a hole rejects a point in the hole but
// accepts one in the body, matching how the fill draws it.
func TestHitRegionEvenOdd(t *testing.T) {
	regs := [][][][]ui.Point{
		{{square(0, 0, 100, 100), square(40, 40, 60, 60)}}, // outer with a hole
	}
	// Even-odd across the region's rings, independent of layout: a point in the body
	// is inside, a point in the hole is out.
	inside := func(x, y float64) bool {
		in := false
		for _, poly := range regs[0] {
			for _, ring := range poly {
				if pointInRing(x, y, ring) {
					in = !in
				}
			}
		}
		return in
	}
	if !inside(10, 10) {
		t.Error("a point in the body reads outside the region")
	}
	if inside(50, 50) {
		t.Error("a point in the hole reads inside the region")
	}
}

// TestMercatorClampsPoles checks the projection stays finite at the poles: an
// unclamped latitude of 90 sends tan to infinity and would paint nothing.
func TestMercatorClampsPoles(t *testing.T) {
	for _, lat := range []float64{90, -90, 120, 85.0511287798} {
		if y := mercatorY(lat); math.IsNaN(y) || math.IsInf(y, 0) {
			t.Errorf("mercatorY(%v) = %v, want finite", lat, y)
		}
	}
	if !(mercatorY(40) > mercatorY(0) && mercatorY(0) > mercatorY(-40)) {
		t.Error("mercator y must grow northward")
	}
}

// TestChoroplethRejectsBadInput locks the panic contract the charts share:
// no regions, a short ring, a twin id, an infinite value, and a bad index
// panic before anything is drawn.
func TestChoroplethRejectsBadInput(t *testing.T) {
	good := GeoRegion{ID: "A", Label: "Alpha", Value: 1, Polygons: []Polygon{{Rings: [][]GeoPoint{{{0, 0}, {1, 0}, {1, 1}, {0, 1}}}}}}
	panics(t, "no regions", func() {
		ui.Render(func(c *ui.Context) { Choropleth(c, "m", nil, ptr(-1), ChoroplethOptions{}) }, 400, 300, 1)
	})
	panics(t, "short ring", func() {
		r := GeoRegion{ID: "A", Label: "Alpha", Value: 1, Polygons: []Polygon{{Rings: [][]GeoPoint{{{0, 0}, {1, 1}}}}}}
		ui.Render(func(c *ui.Context) { Choropleth(c, "m", []GeoRegion{r}, ptr(-1), ChoroplethOptions{}) }, 400, 300, 1)
	})
	panics(t, "twin id", func() {
		a := good
		b := good
		ui.Render(func(c *ui.Context) { Choropleth(c, "m", []GeoRegion{a, b}, ptr(-1), ChoroplethOptions{}) }, 400, 300, 1)
	})
	panics(t, "infinite value", func() {
		r := good
		r.Value = math.Inf(1)
		ui.Render(func(c *ui.Context) { Choropleth(c, "m", []GeoRegion{r}, ptr(-1), ChoroplethOptions{}) }, 400, 300, 1)
	})
	panics(t, "bad selection", func() {
		ui.Render(func(c *ui.Context) { Choropleth(c, "m", []GeoRegion{good}, ptr(7), ChoroplethOptions{}) }, 400, 300, 1)
	})
}

// TestChoroplethRendersSurvives checks a valid two-region map draws and settles
// without asking for endless frames.
func TestChoroplethRendersSurvives(t *testing.T) {
	box := func(x0, y0, x1, y1 float64) Polygon {
		return Polygon{Rings: [][]GeoPoint{{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}}}
	}
	regions := []GeoRegion{
		{ID: "North", Label: "North", Value: 40, Polygons: []Polygon{box(-10, 20, 10, 40)}},
		{ID: "South", Label: "South", Value: 8, Polygons: []Polygon{box(-10, 0, 10, 18)}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		Choropleth(c, "Countries", regions, ptr(-1), ChoroplethOptions{})
	}, 600, 400)
	settles(t, tt, "choropleth")
}

func ptr(v int) *int { return &v }
