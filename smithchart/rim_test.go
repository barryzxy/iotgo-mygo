package smithchart

import (
	"math"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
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

// The three columns are written one outside the other, and a figure is turned
// with the rim: it is its own height that lies along the radius, so a column
// clears the one before it by half their heights rather than by the width a
// standing figure would have had to keep. Spaced by less than that, one
// column's numbers are painted over the next and neither can be read.
func TestRimColumnsAreSpacedByTheFiguresTheyWrite(t *testing.T) {
	for _, pal := range []Palette{DefaultPalette(nil), flatPalette()} {
		columns := rimColumns(AllLabels(), pal)
		if len(columns) != 3 {
			t.Fatalf("a chart asked of every column writes %d of them", len(columns))
		}
		// Turned, a column clears the one before it by their heights: the room a
		// standing figure would have had to keep along the radius is its own
		// width, which is more than two heights together. A graduation spaced by
		// widths is written standing.
		sizes := make([][2]float32, len(columns))
		for i, col := range columns {
			sizes[i][0], sizes[i][1] = rimFigureSize(col.marks, pal)
		}
		for i := 1; i < len(columns); i++ {
			gap := columns[i].at - columns[i-1].at
			if need := sizes[i][1] + sizes[i-1][1]; gap > need {
				t.Errorf("column %d stands %v past column %d, more than the %v of their two heights", i, gap, i-1, need)
			}
			if gap >= sizes[i][0] {
				t.Errorf("column %d is %v past column %d, a figure's %v width: the numbers are standing, not turned", i, gap, i-1, sizes[i][0])
			}
		}
		against := disk{CX: 10000, CY: 10000, R: 10000}
		figures := rimFigures(columns, pal, against)
		for i := range figures {
			for j := i + 1; j < len(figures); j++ {
				a, b := figures[i], figures[j]
				if a.column == b.column {
					continue
				}
				if figuresClash(a, b) {
					t.Errorf("at SmallSize %v, %q of column %d and %q of column %d cover one place: %v apart in radius, %v in angle",
						pal.SmallSize, a.label, a.column, b.label, b.column, abs(a.radius-b.radius), math.Abs(a.angle-b.angle))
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

// figuresClash says whether two of the rim's numbers cover one place. Turned
// with the rim, a figure reaches its height out along the radius and its width
// along the arc, so two of them clash only where the band of radius they cover
// and the arc they cover both meet.
func figuresClash(a, b rimFigure) bool {
	if abs(a.radius-b.radius)*2 >= a.h+b.h {
		return false
	}
	d := math.Mod(a.angle-b.angle, 2*math.Pi)
	if d > math.Pi {
		d -= 2 * math.Pi
	} else if d < -math.Pi {
		d += 2 * math.Pi
	}
	arc := math.Abs(d) * float64((a.radius+b.radius)/2)
	return arc*2 < float64(a.w+b.w)
}

// rimExtent is half the box a turned figure covers on the page: its width lies
// along the tangent and its height out along the radius, so the angle of the
// radius decides how the two share out between x and y.
func rimExtent(f rimFigure, d disk) (float32, float32) {
	phi := f.angle - d.rot
	c, s := math.Abs(math.Cos(phi)), math.Abs(math.Sin(phi))
	return float32(c)*f.h/2 + float32(s)*f.w/2, float32(s)*f.h/2 + float32(c)*f.w/2
}

// A turned scale is only worth having if nobody has to tilt the page to read
// it: the figures under the centre take a half turn back, so no figure's
// numbers ever advance towards the left, whichever way the disk is turned.
func TestRimFiguresAreNeverTurnedUpsideDown(t *testing.T) {
	for _, rot := range []float64{0, math.Pi / 2, -math.Pi / 3} {
		for i := range 360 {
			angle := float64(i) * math.Pi / 180
			deg := float64(rimTurn(angle, rot)) * math.Pi / 180
			if math.Cos(deg) < -1e-6 {
				t.Errorf("at %v degrees of the rim, with the disk turned %v, a figure is turned %v and reads backwards",
					i, rot*180/math.Pi, deg*180/math.Pi)
			}
		}
	}
}

func TestNoTwoRimFiguresAreWrittenOverEachOther(t *testing.T) {
	pal := DefaultPalette(nil)
	columns := rimColumns(AllLabels(), pal)
	room := rimRoom(pal, AllLabels())
	d := diskFor(ui.Rect{W: 640, H: 640}, room)
	if d.R <= 0 {
		t.Fatal("a box of 640 leaves no disk at all")
	}
	figures := rimFigures(columns, pal, d)
	if len(figures) != 136 {
		t.Errorf("the graduated rim writes %d figures, fifty of each wavelength and thirty-six degrees", len(figures))
	}
	for i := range figures {
		a := figures[i]
		// Off the disk's own face, which is where the grid is read from.
		if a.radius-a.h/2 < d.R {
			t.Errorf("%q is laid out inside the chart's edge", a.label)
		}
		// Inside the room asked of the box: the turn lays the figure across the
		// page differently at every angle, and it is that box, not the figure's
		// own width and height, that the edge of the window would cut.
		hx, hy := rimExtent(a, d)
		if a.x-hx < 0 || a.x+hx > 640 || a.y-hy < 0 || a.y+hy > 640 {
			t.Errorf("%q is laid out over the box: %v wide at %v,%v", a.label, 2*hx, a.x, a.y)
		}
		for j := i + 1; j < len(figures); j++ {
			b := figures[j]
			if figuresClash(a, b) {
				t.Errorf("%q of column %d and %q of column %d are written over one another at %v,%v and %v,%v",
					a.label, a.column, b.label, b.column, a.x, a.y, b.x, b.y)
			}
		}
	}
	// The circle closing the band is the outermost thing the rim writes, and the
	// room asked of the box holds it whole.
	if reach := d.R + rimBezel(columns, pal); reach > 320 {
		t.Errorf("the enclosing circle stands at %v, past the %v the box gives up", reach, 320)
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// The graduation is closed by a circle of its own, which is what makes the
// scale read as a band rather than as numbers loose round the chart. It is
// drawn in the scale's colour at the room the rim asked for, so it is looked
// for at the four places where that room is tightest - and nowhere nearer the
// middle, where the disk's own edge already is.
func TestRimClosesItsGraduationWithACircle(t *testing.T) {
	pal := flatPalette()
	labels := Labels{Rings: true, RimLoad: true, RimDegrees: true}
	tt := ui.NewTester(func(c *ui.Context) {
		Chart(c, Props{Labels: labels, Palette: &pal, Label: "Feeder"})
	}, 400, 400)
	tt.Frame()
	img := tt.Image()
	white := s.Color{R: 255, G: 255, B: 255, A: 255}
	d := diskFor(ui.Rect{W: 400, H: 400}, rimRoom(pal, labels))
	if d.R <= 0 {
		t.Fatal("a box of 400 leaves no disk at all")
	}
	at := int(d.R + rimBezel(rimColumns(labels, pal), pal))
	cx, cy := int(d.CX), int(d.CY)
	for _, place := range [][2]int{{cx + at, cy}, {cx - at, cy}, {cx, cy - at}, {cx, cy + at}} {
		if n := paintedBlend(img, place[0]-3, place[1]-3, 7, 7, pal.Tick, white); n == 0 {
			t.Errorf("no scale colour crosses %v, where the circle enclosing the graduation is drawn", place)
		}
	}
	// Inside the band the circle closes there is only the chart's own face: a
	// second ring of the scale's colour would be a bezel drawn twice over.
	if n := paintedBlend(img, cx+at-14, cy-3, 10, 7, pal.Tick, white); n > 0 {
		t.Errorf("%d pixels of scale colour stand inside the enclosing circle", n)
	}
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
