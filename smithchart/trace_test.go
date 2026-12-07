package smithchart

import (
	"testing"
)

// The chevron that closes a sweep stood on the reading one past the sweep's last
// one, so a chart asked for direction arrows died on an index out of range
// instead of marking the end the sweep came to.
func TestSweepChevronStandsOnTheLastReading(t *testing.T) {
	// Three readings, the last of them 1 + j2, which the disk a 320 box gives up
	// paints at 240,80. The stride is the whole sweep, so the one chevron arrows
	// can be asked for is the closing one.
	sweep := []Z{{R: 1, X: 0}, {R: 2, X: 1}, {R: 1, X: 2}}
	// The line is laid as wide as an arrow is to be, so that what is counted in
	// the box round the sweep's end is the triangle and not its blend.
	inks := func(arrows bool) int {
		pal := flatPalette()
		pal.TraceWidth = 6
		tt, _, _ := chartTester(320, 320, Props{
			Palette: &pal,
			Traces:  []Trace{{Points: sweep, Arrows: arrows, ArrowEvery: len(sweep)}},
		})
		return painted(tt.Image(), 224, 70, 30, 30, pal.Trace)
	}
	// The line runs into the box either way, so what is asked is the difference
	// the marking makes, not how many pixels a triangle of that size is.
	if plain, marked := inks(false), inks(true); marked <= plain+40 {
		t.Errorf("a sweep asked for a closing chevron painted %d of its colour where the line alone paints %d", marked, plain)
	}
}
