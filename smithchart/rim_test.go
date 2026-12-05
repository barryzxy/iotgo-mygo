package smithchart

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The degrees round the edge are the angle of the reflection coefficient, and
// a printed chart carries them at two degrees: 180 of them round a half
// wavelength, numbered every tenth. Those counts are the chart's, so a change
// to the graduation has to be a decision and not a slip.
func TestRimDegreesAreTheAngleRoundTheEdge(t *testing.T) {
	marks := RimDegrees(rimDegreesStep, rimDegreesLabel)
	if len(marks) != 180 {
		t.Fatalf("the angle scale carries %d marks, want one every 2 degrees", len(marks))
	}
	// It begins at the short circuit, at the left-hand edge, as 180.
	if marks[0].Label != "180" {
		t.Errorf("the angle scale begins %q", marks[0].Label)
	}
	if !nearly(marks[0].Angle, math.Pi) {
		t.Errorf("180 degrees stands at %v, not the short circuit", marks[0].Angle)
	}
	numbered, last := 0, ""
	for _, m := range marks {
		if m.Label == "" {
			continue
		}
		numbered++
		last = m.Label
		// The figure says the angle, and the angle is what RimMark holds.
		a, err := strconv.ParseFloat(strings.Replace(m.Label, minus, "-", 1), 64)
		if err != nil {
			t.Fatalf("the angle scale is numbered %q", m.Label)
		}
		if got := At(m.Angle, 1).Angle() * 180 / math.Pi; math.Abs(got-a) > 1e-9 {
			t.Errorf("the mark numbered %s stands at %v degrees", m.Label, got)
		}
	}
	if numbered != 36 {
		t.Errorf("the angle scale numbers %d of its marks, want every tenth degree", numbered)
	}
	// It stops short of coming back round to 180 a second time, and so ends
	// one numbered mark before the turn is whole.
	if last != minus+"170" {
		t.Errorf("the angle scale's last figure is %q, want −170", last)
	}
	// The cardinal places are where the chart has them: 90 above the centre,
	// 0 at the open circuit and −90 under it.
	for _, want := range []struct {
		label string
		angle float64
	}{{"90", math.Pi / 2}, {"0", 0}, {minus + "90", -math.Pi / 2}} {
		var found *RimMark
		for i := range marks {
			if marks[i].Label == want.label {
				found = &marks[i]
			}
		}
		if found == nil {
			t.Fatalf("the angle scale never writes %q", want.label)
		}
		if !nearly(found.Angle, want.angle) {
			t.Errorf("%q is written at %v, not %v", want.label, found.Angle, want.angle)
		}
	}
	// A scale with no room in it, or numbered oftener than it is marked, is no
	// scale at all - the same answer the wavelengths' one gives.
	if len(RimDegrees(0, 10)) != 0 || len(RimDegrees(5, 2)) != 0 {
		t.Error("an impossible graduation of the degrees was taken for a scale")
	}
}

// The two wavelength columns are one scale read each way: the same places, the
// same figures a half wavelength apart, which is what the short circuit and the
// open circuit both come to.
func TestRimLoadColumnNumbersTheSamePlacesTheOtherWay(t *testing.T) {
	gen, load := RimTicks(rimStep, rimLabel), RimTicksLoad(rimStep, rimLabel)
	if len(gen) != 250 || len(load) != 250 {
		t.Fatalf("the wavelength columns carry %d and %d marks, want 250 apiece", len(gen), len(load))
	}
	numbered, last := 0, ""
	for i := range gen {
		if gen[i].Angle != load[i].Angle {
			t.Fatalf("the two columns disagree about where mark %d stands", i)
		}
		if (gen[i].Label == "") != (load[i].Label == "") {
			t.Fatalf("mark %d is numbered in one column and not the other", i)
		}
		if gen[i].Label == "" {
			continue
		}
		numbered++
		last = load[i].Label
		// Read together they say one thing: a half wavelength, the whole turn
		// round the chart.
		g, err := strconv.ParseFloat(gen[i].Label, 64)
		if err != nil {
			t.Fatalf("the generator column is numbered %q", gen[i].Label)
		}
		l, err := strconv.ParseFloat(strings.Replace(load[i].Label, minus, "-", 1), 64)
		if err != nil {
			t.Fatalf("the load column is numbered %q", load[i].Label)
		}
		if math.Abs(g+l-0.5) > 1e-12 {
			t.Errorf("%s toward the generator is %s toward the load", gen[i].Label, load[i].Label)
		}
	}
	if numbered != 50 {
		t.Errorf("the load column numbers %d of its marks, want fifty", numbered)
	}
	// The scale begins at the short circuit, where a wave has as far to go to
	// the load as it has already come from the generator, and ends a hundredth
	// before coming back round to it: the last figure, not the last mark, since
	// the scale is graduated finer than it is numbered.
	if load[0].Label != "0.50" {
		t.Errorf("the load column begins %q, want 0.50", load[0].Label)
	}
	if last != "0.01" {
		t.Errorf("the load column ends %q, want 0.01", last)
	}
	if len(RimTicksLoad(0, 0.01)) != 0 {
		t.Error("a load scale of no step marks the rim")
	}
}

// The room asked of the box is measured from the furthest column written and
// the widest figure in it: too little and the outermost numbers are cut off,
// too much and the chart is shrunk for figures it was never asked to write.
func TestTheRimAsksRoomForItsOwnFurthestColumn(t *testing.T) {
	pal := DefaultPalette(nil)
	if got := rimRoom(pal, Labels{}); got != 0 {
		t.Errorf("a chart that writes no column of the rim asks for %v of room", got)
	}
	// Each column is written outside the one before it, so a chart asked of
	// more of them never gives up less room: an outer column whose figures are
	// cut off by the edge of the box is a scale that was told and not written.
	for _, less := range []Labels{{Rings: true}, {RimLoad: true}, {RimDegrees: true}, {Rings: true, RimLoad: true}} {
		for _, more := range []Labels{{Rings: true, RimLoad: true}, AllLabels(), {RimLoad: true, RimDegrees: true}, AllLabels()} {
			if !hasColumn(less, more) {
				continue
			}
			if a, b := rimRoom(pal, less), rimRoom(pal, more); a > b {
				t.Errorf("%+v asks %v of room while the columns added to it ask %v", less, a, b)
			}
		}
	}
}

// The three columns are written one outside the other, and a figure is written
// upright: it is its own width that lies along the radius, and the columns all
// pass the short circuit along one line. Spaced by less than the figures they
// carry call for, one column's numbers are painted over the next and neither
// can be read. How far out they are is measured on a disk that leaves the box
// no room to crowd the figures together, so that only the columns' own spacing
// is being asked about.
func TestRimColumnsAreSpacedByTheFiguresTheyWrite(t *testing.T) {
	for _, pal := range []Palette{DefaultPalette(nil), flatPalette()} {
		columns := rimColumns(AllLabels(), pal)
		if len(columns) != 3 {
			t.Fatalf("a chart asked of every column writes %d of them", len(columns))
		}
		against := disk{CX: 10000, CY: 10000, R: 10000}
		figures := rimFigures(columns, pal, against)
		for i := range figures {
			for j := i + 1; j < len(figures); j++ {
				a, b := figures[i], figures[j]
				if a.column == b.column {
					continue
				}
				if abs(a.x-b.x)*2 < a.w+b.w && abs(a.y-b.y)*2 < a.h+b.h {
					t.Errorf("at SmallSize %v, %q of column %d and %q of column %d stand over one another %v apart in x and %v in y",
						pal.SmallSize, a.label, a.column, b.label, b.column, abs(a.x-b.x), abs(a.y-b.y))
				}
			}
		}
	}
	// The columns are stacked outward in the order a printed chart has them,
	// and a chart asked of one of them alone writes it nearest the edge.
	if one := rimColumns(Labels{RimDegrees: true}, DefaultPalette(nil)); len(one) != 1 {
		t.Errorf("a chart asked of one column writes %d of them", len(one))
	} else if !(one[0].at < rimColumns(AllLabels(), DefaultPalette(nil))[2].at) {
		t.Error("the degrees alone are written further out than the three of them")
	}
}

func TestNoTwoRimFiguresAreWrittenOverEachOther(t *testing.T) {
	pal := DefaultPalette(nil)
	columns := rimColumns(AllLabels(), pal)
	d := diskFor(ui.Rect{W: 640, H: 640}, rimRoom(pal, AllLabels()))
	if d.R <= 0 {
		t.Fatal("a box of 640 leaves no disk at all")
	}
	figures := rimFigures(columns, pal, d)
	if len(figures) != 136 {
		t.Errorf("the graduated rim writes %d figures, fifty of each wavelength and thirty-six degrees", len(figures))
	}
	for i := range figures {
		a := figures[i]
		// The room asked for is the room taken: nothing is cut off at the edge
		// of a box measured to hold it.
		if a.x-a.w/2 < 0 || a.y-a.h/2 < 0 || a.x+a.w/2 > 640 || a.y+a.h/2 > 640 {
			t.Errorf("%q is laid out over the box: %v wide at %v,%v", a.label, a.w, a.x, a.y)
		}
		// Off the disk's own face, which is where the grid is read from.
		if dx, dy := a.x-d.CX, a.y-d.CY; dx*dx+dy*dy < d.R*d.R {
			t.Errorf("%q is laid out inside the chart's edge", a.label)
		}
		for j := i + 1; j < len(figures); j++ {
			b := figures[j]
			if abs(a.x-b.x)*2 < a.w+b.w && abs(a.y-b.y)*2 < a.h+b.h {
				t.Errorf("%q of column %d and %q of column %d are written over one another at %v,%v and %v,%v",
					a.label, a.column, b.label, b.column, a.x, a.y, b.x, b.y)
			}
		}
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// hasColumn says whether every column the first set writes is written by the
// second as well, which is how the room asked for is compared across sets of
// columns that are each other's subsets.
func hasColumn(less, more Labels) bool {
	for _, on := range []func(Labels) bool{
		func(l Labels) bool { return l.Rings },
		func(l Labels) bool { return l.RimLoad },
		func(l Labels) bool { return l.RimDegrees },
	} {
		if on(less) && !on(more) {
			return false
		}
	}
	return true
}
