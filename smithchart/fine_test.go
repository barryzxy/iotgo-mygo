package smithchart

import (
	"testing"
)

// The dense net is drawn for a ladder of values rather than the handful the
// grid is named for, and every rung of it has to be a curve the chart can
// actually draw: a value the mapping has no ring for would take the path off
// into a NaN and the whole net with it.
func TestFineLaddersTableRealRings(t *testing.T) {
	res, react := FineResistance(), FineReactance()
	// Denser than the named grid by a wide margin, which is the point of it.
	if len(res) < 40 {
		t.Errorf("the resistance ladder carries %d rings, want a printed chart's crowding", len(res))
	}
	if len(react) < 60 {
		t.Errorf("the reactance ladder carries %d arcs, want a printed chart's crowding", len(react))
	}
	for _, v := range res {
		if _, ok := ResistanceRing(v); !ok {
			t.Errorf("a resistance of %v rings no curve", v)
		}
	}
	for _, v := range react {
		if _, ok := ReactanceRing(v); !ok {
			t.Errorf("a reactance of %v is no arc", v)
		}
	}
	// In order, told once each, and mirrored: an inductance and the
	// capacitance it stands for are drawn together or the axis is a boundary
	// the chart never said it had.
	for i := 1; i < len(res); i++ {
		if res[i] <= res[i-1] {
			t.Errorf("the resistance ladder runs %v after %v", res[i], res[i-1])
		}
	}
	seen := map[float64]bool{}
	for _, v := range react {
		seen[v] = true
	}
	for _, v := range react {
		if v == 0 {
			t.Error("the ladder tables the axis as an arc")
		}
		if !seen[-v] {
			t.Errorf("a reactance of %v is mirrored by none", v)
		}
	}
	// The values a caller would ask the dense net for are all in it, at the
	// tenths a measurement is read to and the round numbers it is quoted at.
	for _, v := range []float64{0.05, 0.1, 0.2, 0.3, 0.5, 0.7, 1, 1.5, 2, 3, 5, 10, 20, 50} {
		if !has(res, v) {
			t.Errorf("the resistance ladder drops %v", v)
		}
	}
	for _, v := range []float64{0.05, 0.1, 0.2, 0.3, 0.5, 0.7, 1, 1.5, 2, 3, 5, 10} {
		if !has(react, v) || !has(react, -v) {
			t.Errorf("the reactance ladder drops ±%v", v)
		}
	}
}

// has says whether a ladder carries a value.
func has(set []float64, v float64) bool {
	for _, got := range set {
		if got == v {
			return true
		}
	}
	return false
}

// The dense net is the chart's quietest layer: drawn under the grid it is read
// from, kept inside the disk it is drawn on, and asked for by name.
func TestFineGridIsDrawnUnderTheChartAndNotPastIt(t *testing.T) {
	off, pal, _ := chartTester(320, 320, Props{})
	if n := painted(off.Image(), 0, 0, 320, 320, pal.Fine); n != 0 {
		t.Errorf("a chart that asked for no dense net painted %d pixels of one", n)
	}
	tt, pal, _ := chartTester(320, 320, Props{Labels: Labels{FineGrid: true}})
	img := tt.Image()
	if n := painted(img, 60, 60, 200, 200, pal.Fine); n == 0 {
		t.Error("the dense net left nothing between the rings it is drawn under")
	}
	// Past the edge there is nothing to read a value off, and a curve run out
	// there would be read as the disk's own.
	for _, c := range [][4]int{{0, 0, 40, 40}, {280, 0, 40, 40}, {0, 280, 40, 40}, {280, 280, 40, 40}} {
		if n := painted(img, c[0], c[1], c[2], c[3], pal.Fine); n > 0 {
			t.Errorf("%d pixels of the dense net were painted in the corner at %v", n, c)
		}
	}
}

// The switch reaches the painter rather than staying a note in the props: the
// dense net a chart is drawn with is the thinned ladder, and the middle of it is
// still a net and not an empty disk.
func TestThinningCutsLinesOutOfThePaintedNet(t *testing.T) {
	props := Props{Labels: Labels{FineGrid: true}}
	full, pal, _ := chartTester(320, 320, props)
	thin, _, _ := chartTester(320, 320, Props{
		Labels: props.Labels,
		Grid:   Grid{Thin: true},
	})
	before, after := painted(full.Image(), 0, 0, 320, 320, pal.Fine), painted(thin.Image(), 0, 0, 320, 320, pal.Fine)
	if after >= before {
		t.Errorf("thinning left %d pixels of the dense net against %d, so it cut no line", after, before)
	}
	if n := painted(thin.Image(), 120, 120, 80, 80, pal.Fine); n == 0 {
		t.Error("a thinned dense net painted nothing about the centre, which is not crowded")
	}
}
