package smithchart

import (
	"math"
	"os"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The admittance net is the impedance one held the other way about - the same
// disk half a turn round, in a colour of its own - because a parallel
// equivalent is a series one read from the short circuit end. Painted in the
// grid's own colour it would be read as one net that makes no sense, and
// painted without being asked for it would be a shading nobody chose.
func TestAdmittanceNetIsTheImpedanceOneTurnedOver(t *testing.T) {
	off, pal, _ := chartTester(320, 320, Props{
		Grid: Grid{Density: DensityCoarse},
	})
	if n := painted(off.Image(), 0, 0, 320, 320, pal.Admittance); n != 0 {
		t.Errorf("%d pixels of the second net were painted while it was off", n)
	}
	// The two ladders are counted on two charts rather than off one picture: a
	// chart draws its second net over the first, so where the two cross the
	// pixel is the second one's color, and the first would come out short by
	// exactly the places they have in common - which is most of them.
	series, pal, _ := chartTester(320, 320, Props{Grid: Grid{Density: DensityCoarse}})
	rings := painted(series.Image(), 0, 0, 320, 320, pal.Ring)
	only, pal, _ := chartTester(320, 320, Props{
		Grid: Grid{Density: DensityOff, Admittance: true, AdmittanceDensity: DensityCoarse},
	})
	img := only.Image()
	if n := painted(img, 0, 0, 320, 320, pal.Ring); n != 0 {
		t.Errorf("%d pixels of the impedance net were painted where only the second one was asked for", n)
	}
	if n := painted(img, 0, 0, 320, 320, pal.Admittance); n < rings*95/100 || n > rings*105/100 {
		t.Errorf("the second net painted %d pixels against the first's %d, at the same ladder", n, rings)
	}
	// Both together, then, each keeping its own half of the disk: the ring of a
	// unit resistance crosses the axis halfway out to the open circuit, and the
	// conductance of the same value is that curve about the centre, halfway out
	// to the short one.
	both, pal, _ := chartTester(320, 320, Props{
		Grid: Grid{Resistance: []float64{1}, Reactance: []float64{},
			Admittance: true, AdmittanceDensity: DensityCoarse},
	})
	img = both.Image()
	if n := painted(img, 220, 60, 40, 40, pal.Ring); n == 0 {
		t.Error("the impedance net moved when the second one was switched on")
	}
	if n := painted(img, 60, 60, 40, 40, pal.Admittance); n == 0 {
		t.Error("the conductance net is not the impedance one a half turn round")
	}
	// Its figures are painted in its own colour too, and only while the net
	// they name is drawn: a number beside a curve that is not there is a wrong
	// number said confidently.
	net, pal, _ := chartTester(320, 320, Props{
		Grid:   Grid{Density: DensityCoarse, Admittance: true, AdmittanceDensity: DensityCoarse},
		Labels: Labels{Conductance: true, Susceptance: true},
	})
	if painted(net.Image(), 0, 0, 320, 320, pal.Admittance) <= rings {
		t.Error("the second net's figures were not painted in its own colour")
	}
	solo, pal, _ := chartTester(320, 320, Props{
		Grid:   Grid{Density: DensityCoarse},
		Labels: Labels{Conductance: true, Susceptance: true},
	})
	if n := painted(solo.Image(), 0, 0, 320, 320, pal.Admittance); n != 0 {
		t.Errorf("%d pixels of conductance figures were painted over a chart with no conductance net", n)
	}
}

// The second net is drawable one family at a time, the way the impedance one
// already is, because a panel that offers rings and arcs separately has to be
// able to ask for one of them. The three are counted on three charts: the two
// families cross, and where they do the pixel is the colour of whichever was
// stroked last, so a single picture cannot tell them apart.
func TestAdmittanceFamiliesAreDrawnOneAtATime(t *testing.T) {
	asked := func(empty string) int {
		g := Grid{Density: DensityOff, Admittance: true, AdmittanceDensity: DensityCoarse}
		switch empty {
		case "arcs":
			g.Susceptance = []float64{}
		case "rings":
			g.Conductance = []float64{}
		}
		ch, pal, _ := chartTester(320, 320, Props{Grid: g})
		return painted(ch.Image(), 0, 0, 320, 320, pal.Admittance)
	}
	whole, rings, arcs := asked(""), asked("arcs"), asked("rings")
	if rings >= whole {
		t.Errorf("emptying the arcs left the net whole: %d of %d pixels", rings, whole)
	}
	if arcs >= whole {
		t.Errorf("emptying the rings left the net whole: %d of %d pixels", arcs, whole)
	}
	// Each half still has to be a family rather than a stray: a list that was
	// mistaken for "no ladder at all" would leave a bare disk and pass the two
	// checks above.
	if rings < whole/5 || arcs < whole/5 {
		t.Errorf("one family is a sliver of the net: rings %d, arcs %d, whole %d", rings, arcs, whole)
	}
}

// The Q arcs are a family of their own: each is the places whose reactance is
// that many times the resistance it comes with, so every one of them runs
// through both the short circuit and the open one, and the family stands on
// both sides of the axis - the inductive above, the capacitive below, which is
// one quality said twice.
func TestQualityArcsStandOnBothSidesOfTheAxis(t *testing.T) {
	bare := Grid{Resistance: []float64{}, Reactance: []float64{}}
	plain, pal, _ := chartTester(320, 320, Props{Grid: bare})
	if n := painted(plain.Image(), 0, 0, 320, 320, pal.Quality); n != 0 {
		t.Errorf("%d pixels of the Q arcs were painted while they were off", n)
	}
	q, pal, _ := chartTester(320, 320, Props{Grid: bare, Labels: Labels{Quality: true}})
	img := q.Image()
	if n := painted(img, 0, 0, 320, 320, pal.Quality); n < 500 {
		t.Errorf("the Q arcs gave %d pixels, want a family of them across the disk", n)
	}
	// Both ends of the axis are on every arc, which is where a reactance of
	// that multiple is either nothing at all or the whole of it.
	if n := painted(img, 2, 140, 20, 40, pal.Quality); n == 0 {
		t.Error("no Q arc reached the short circuit")
	}
	if n := painted(img, 300, 140, 20, 40, pal.Quality); n == 0 {
		t.Error("no Q arc reached the open circuit")
	}
	// And the lower half is the upper one mirrored in the axis. It is not
	// asked for to the pixel: an arc is numbered at its own top, above the
	// axis, so the figures are counted on one side only.
	up := painted(img, 40, 40, 240, 115, pal.Quality)
	down := painted(img, 40, 165, 240, 115, pal.Quality)
	if down < up*90/100 || down > up*110/100 {
		t.Errorf("the Q arcs painted %d pixels under the axis against %d above it", down, up)
	}
}

// The two coordinate lines are one line across the disk each, and each asked
// for on its own: the axis is the one every ring is numbered along, the other
// one squares a reading against it. Neither comes for the other, or a chart
// asked for one line would be given two.
func TestCoordinateLinesAreDrawnEachOnItsOwn(t *testing.T) {
	bare := Grid{Resistance: []float64{}, Reactance: []float64{}}
	axis, pal, _ := chartTester(320, 320, Props{Grid: bare, Labels: Labels{Axis: true}})
	img := axis.Image()
	// The box leaves a disk of a hundred and sixty of radius centred in it, so
	// the axis runs across the middle of the box and nothing else is drawn in
	// its colour.
	if n := painted(img, 40, 157, 240, 6, pal.Axis); n < 200 {
		t.Errorf("the axis gave %d pixels across the disk, want the line the grid is read against", n)
	}
	if n := painted(img, 157, 20, 6, 120, pal.Axis); n != 0 {
		t.Errorf("%d pixels of the other coordinate line were painted for the axis alone", n)
	}
	cross, pal, _ := chartTester(320, 320, Props{Grid: bare, Labels: Labels{Coordinates: true}})
	img = cross.Image()
	if n := painted(img, 157, 40, 6, 240, pal.Axis); n < 200 {
		t.Errorf("the coordinate line square across the axis gave %d pixels", n)
	}
	if n := painted(img, 20, 157, 120, 6, pal.Axis); n != 0 {
		t.Errorf("%d pixels of the axis were painted for the coordinate line alone", n)
	}
	// A chart that asks for neither keeps its grid and loses both lines, which
	// is what a caller wanting only a sweep on the disk wants.
	plain, pal, _ := chartTester(320, 320, Props{Grid: bare})
	if n := painted(plain.Image(), 0, 0, 320, 320, pal.Axis); n != 0 {
		t.Errorf("%d pixels of coordinate lines were painted on a chart that asked for none", n)
	}
}

// A chart asked for less of its box is the same chart drawn smaller, and read
// the same way: the edge comes in, the pointer finds the impedance painted
// under it, and a measurement taken on a shrunk chart is the measurement that
// was made rather than the pixel it was made at.
func TestScaleShrinksTheDiskAndNotTheReading(t *testing.T) {
	var view View
	tt, pal, got := chartTester(320, 320, Props{View: &view, Scale: 0.5, Label: "Feeder"})
	img := tt.Image()
	// Half the box's room is a disk of eighty, so its face stops about where a
	// full-size chart's own r = 5 ring would stand and never reaches the box's
	// far side. The face's own color is what says so: a Tester leaves what
	// nothing painted white, which is the color an edge is often given, so
	// counting the edge there would only be counting the empty box.
	if n := painted(img, 200, 156, 40, 8, pal.Disk); n == 0 {
		t.Error("a chart asked for half its box left its own disk unpainted")
	}
	if n := painted(img, 250, 156, 40, 8, pal.Disk); n != 0 {
		t.Errorf("%d pixels of the disk's face reached where a full-size disk is", n)
	}
	// A quarter of the way from the centre out to the edge the chart was shrunk
	// to is a reflection of a half, which is a resistance of three - and letting
	// go there tells the app the same thing.
	tt.MoveTo(ui.Point{X: 200, Y: 160})
	tt.Frame()
	if !view.Shown || math.Abs(view.Picked.R-3) > 0.05 {
		t.Errorf("200,160 on a half-size chart reads %v, want the 3 painted there", view.Picked)
	}
	tt.ClickAt(ui.Point{X: 200, Y: 160})
	tt.Frame()
	if p := got(); len(p) != 1 || math.Abs(p[0].R-3) > 0.05 {
		t.Errorf("letting go on a shrunk chart told the app %v", got())
	}
	// The very same pixel on a chart left at its own size is a different
	// measurement, which is the one thing a zoom that only shrank the painting
	// and not the reading would get wrong.
	var full View
	tt, pal, _ = chartTester(320, 320, Props{View: &full, Label: "Feeder"})
	img = tt.Image()
	// The strip the shrunk chart gave up is face on a chart left at its own
	// size, which is what keeps the assertion above from being about nothing.
	if n := painted(img, 250, 156, 40, 8, pal.Disk); n == 0 {
		t.Error("a full-size chart's disk does not reach where its own face is")
	}
	tt.MoveTo(ui.Point{X: 200, Y: 160})
	tt.Frame()
	if math.Abs(full.Picked.R-1.667) > 0.02 {
		t.Errorf("200,160 reads %v on a full-size chart, want what its own edge says", full.Picked)
	}
}

// A chart zoomed past the room it was given is cut to that room. The box is
// the promise the chart makes the app it stands in - what runs off the edge is
// the middle of the disk drawn larger, not the rim's figures landing on a
// neighbour's title - and the box's own Clip says nothing about what a Draw
// callback paints, so the chart has to say it itself.
func TestZoomedChartKeepsItsPaintInsideItsBox(t *testing.T) {
	pal := flatPalette()
	// No rim is asked for so that the margin stays small and the face is the
	// chart's own colour for most of the box: what is looked for below is a
	// colour, and an edge is the white a Tester leaves un-painted, which every
	// empty band would answer with.
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(50)).Children(func() {
			ui.Box().Style(s.Width(200), s.Height(200)).Children(func() {
				Chart(Props{
					Scale:   2,
					Labels:  Labels{Resistance: true, Reactance: true},
					Palette: &pal,
					Label:   "Feeder",
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	img := tt.Image()
	if n := painted(img, 50, 50, 200, 200, pal.Disk); n < 30000 {
		t.Fatalf("the zoomed chart painted only %d pixels of its own face in the box", n)
	}
	for _, band := range []struct {
		name       string
		x, y, w, h int
	}{
		{"above", 0, 0, 300, 50},
		{"below", 0, 250, 300, 50},
		{"left", 0, 50, 50, 200},
		{"right", 250, 50, 50, 200},
	} {
		for _, what := range []struct {
			say string
			c   s.Color
		}{
			{"the disk's face", pal.Disk},
			{"a ring", pal.Ring},
			{"a ring's figure", pal.Text},
		} {
			if n := painted(img, band.x, band.y, band.w, band.h, what.c); n != 0 {
				t.Errorf("%d pixels of %s were painted %s the chart's box", n, what.say, band.name)
			}
		}
	}
	quiet(t, tt)

}

// A picture of the whole shelf of options, for a person to look at: the second
// net under a colour of its own, the Q arcs, the two coordinate lines, the
// standing wave laid along the axis and the chart zoomed past the edge of its
// box. MM_FRAMES names the directory, and none of the pixels are asserted.
func TestChartPictureOfEveryOption(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("set MM_FRAMES to write a smithchart options picture")
	}
	labels := Labels{
		Rings: true, RimLoad: true, RimDegrees: true,
		Resistance: true, Reactance: true, Conductance: true, Susceptance: true,
		Axis: true, Coordinates: true, Quality: true, StandingWave: true,
	}
	for _, whole := range []struct {
		name   string
		grid   Grid
		scale  float64
		rotate float64
	}{
		{"smithchart-options.png", Grid{Admittance: true, AdmittanceDensity: DensityCoarse}, 1, 0},
		{"smithchart-options-fine.png", Grid{Density: DensityFine, Admittance: true, AdmittanceDensity: DensityCoarse}, 1, 0},
		{"smithchart-options-zoom.png", Grid{Admittance: true, AdmittanceDensity: DensityCoarse}, 1.7, 0},
		{"smithchart-options-turned.png", Grid{Density: DensityCoarse}, 1, 180},
	} {
		var view View
		var pal Palette
		tt := ui.NewTester(func() {
			pal = DefaultPalette(ui.Untrack(ui.Current().Theme))
			Chart(Props{
				View:    &view,
				Palette: &pal,
				Label:   "Feeder",
				Grid:    whole.grid,
				Labels:  labels,
				Scale:   whole.scale,
				Rotate:  whole.rotate,
				Points: []Point{
					{Z: Z{R: 1.92, X: -0.34}, Name: "Input"},
					{Z: Z{R: 0.35, X: 0.9}, Name: "Load", VSWR: true},
				},
				OnPick: func(Z) {},
			})
		}, 560, 480)
		tt.SetDark(true)
		tt.Frame()
		view.Show(Z{R: 0.35, X: 0.9})
		tt.Frame()
		saveShot(t, dir, whole.name, tt.Image())
	}
	// And the plainest chart the options can leave: no net at all, the sweep
	// only, so a person can see that switching a grid off is not switching the
	// chart off.
	var pal Palette
	tt := ui.NewTester(func() {
		pal = DefaultPalette(ui.Untrack(ui.Current().Theme))
		Chart(Props{
			Palette: &pal,
			Label:   "Feeder",
			Grid:    Grid{Density: DensityOff},
			Labels:  Labels{Axis: true},
			Traces: []Trace{{Name: "Sweep", Points: []Z{
				{R: 0.4, X: 1.2}, {R: 0.9, X: 0.4}, {R: 1.8, X: -0.2}, {R: 3.5, X: -1.1},
			}}},
		})
	}, 560, 480)
	tt.SetDark(true)
	tt.Frame()
	saveShot(t, dir, "smithchart-plain.png", tt.Image())
	quiet(t, tt)

}
