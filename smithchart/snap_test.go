package smithchart

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// onPlane is an impedance stated as the place on the chart it is drawn at, for
// a test that cares where a sweep runs rather than what it was sampled at.
func onPlane(re, im float64) Z { return Gamma{Re: re, Im: im}.Z() }

// snapAt shows a chart of these props in a 320's box, which leaves a disk of
// 160 to the radius and so makes the chart's pull worth a twelfth of the plane,
// puts the pointer at one place, and hands back what it is reading.
func snapAt(props Props, x, y float32) View {
	var v View
	props.View = &v
	props.Label = "Feeder"
	tt, _, _ := chartTester(320, 320, props)
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Frame()
	return v
}

// The pull onto the net is onto the crossing the pointer stands nearest, so the
// reading says the impedance those two figures say together; past the pull it
// keeps the plain place it stands on, which is what reading between the lines is
// for. With no snap asked for, which is what a chart has always done, the same
// pointer reads exactly where it stands.
func TestPointerSnapsToTheCrossingItStandsNear(t *testing.T) {
	// The grid crosses itself at 1 + j1, which is painted at 192,96.
	snap := Props{Snap: Snap{Grid: true}}
	// Three DIP under that crossing is still where a hand was pointing.
	if v := snapAt(snap, 192, 99); !nearly(v.Picked.R, 1) || !nearly(v.Picked.X, 1) {
		t.Errorf("3 DIP off the 1 + j1 crossing reads %v, want the crossing", v.Picked)
	}
	// Fourteen DIP off it is past the twelve the chart's smallest figures are
	// written at, so the reactance is the pointer's own again.
	if v := snapAt(snap, 192, 110); nearly(v.Picked.X, 1) || math.Abs(v.Picked.X-1) < 0.01 {
		t.Errorf("14 DIP off the crossing still reads %v, want the place it stands on", v.Picked)
	}
	// Unsnaped, the same pixel is neither of those: it is the 0.97 of an
	// impedance no ring is drawn at.
	if v := snapAt(Props{}, 192, 99); nearly(v.Picked.X, 1) {
		t.Errorf("a chart with no snap asked for rounded its own place to %v", v.Picked)
	} else if math.Abs(v.Picked.X-0.971) > 1e-3 {
		t.Errorf("3 DIP under the crossing reads %v, want the plain 0.97 or so", v.Picked)
	}
}

// Only the curves the chart is drawn for are crossed, and the axis is one of
// them only where it is drawn: a pull onto a ring nobody stroked, or onto the
// line of no reactance nobody laid, would hand over figures the disk does not
// show. The reactance is what tells the two apart, since the resistance is near
// enough the same either way - which is exactly what the axis crossing is.
func TestOnlyTheCurvesOnTheDiskSnap(t *testing.T) {
	// Six DIP under where the 0.2 ring would cross the axis, at 53,160.
	const x, y = 53, 166
	with := snapAt(Props{Snap: Snap{Grid: true}, Labels: Labels{Axis: true}}, x, y)
	if !nearly(with.Picked.R, 0.2) || !nearly(with.Picked.X, 0) {
		t.Errorf("the drawn axis gave %v, want the 0.2 it is crossed at", with.Picked)
	}
	// The axis is what makes a reactance of none at all a place to land on, so
	// without it the pointer keeps its own.
	without := snapAt(Props{Snap: Snap{Grid: true}}, x, y)
	if math.Abs(without.Picked.X) < 1e-3 {
		t.Errorf("a chart that draws no axis read %v, pulled onto a line that is not there", without.Picked)
	}
	// A chart that does not draw that ring cannot be pointed at it either, axis
	// and all: the coarse ladder keeps 0.5, 1 and 2.
	coarse := snapAt(Props{
		Snap:   Snap{Grid: true},
		Labels: Labels{Axis: true},
		Grid:   Grid{Density: DensityCoarse},
	}, x, y)
	if math.Abs(coarse.Picked.X) < 1e-3 {
		t.Errorf("a coarse net read %v, crossed on a ring it never strokes", coarse.Picked)
	}
}

// A net thinned at the crowded ends gives up the rings it cut as targets: the
// pull lands on a curve the disk shows or nowhere at all. The test counts what it
// pulled so that it cannot pass by pulling nowhere.
func TestThinGivesUpTheCrossingsItCut(t *testing.T) {
	reach, gap := float32(160), figureGap(flatPalette())
	kept := thinResistance(FineResistance(), reach, gap)
	props := Props{
		Snap:   Snap{Grid: true},
		Labels: Labels{Axis: true},
		Grid:   Grid{Density: DensityFine, Thin: true},
	}
	pulled, cut := 0, 0
	for _, r := range FineResistance() {
		if slices.Contains(kept, r) {
			continue
		}
		cut++
		v := snapAt(props, 160+float32((r-1)/(r+1))*reach, 153)
		if !v.Shown {
			continue
		}
		if nearly(v.Picked.R, r) && math.Abs(v.Picked.X) < 1e-6 {
			t.Errorf("the pointer near the cut ring %v reads it as %v, which is on the disk nowhere", r, v.Picked)
		}
		// Any pull at all lands on a curve crossing the axis, where no
		// reactance is, which is the one thing a plain place under it is not.
		if math.Abs(v.Place().Im) < 1e-9 {
			pulled++
		}
	}
	if cut == 0 {
		t.Fatal("thinning cut nothing, so the crowded ends were never asked about")
	}
	if pulled == 0 {
		t.Error("no pointer near a cut rung was pulled anywhere, so this proves nothing about what it may pull to")
	}
}

// A pointer passing over a sweep is pulled onto the line it is following, at the
// place on the line rather than at the nearest measurement, since a sweep is read
// as a line. What the app is told when the pointer lets go is that place too.
func TestPointerSnapsToTheSweepItPassesOver(t *testing.T) {
	sweep := Trace{Name: "Feeder", Points: []Z{onPlane(-0.2, 0.2), onPlane(0.6, 0.2)}}
	props := Props{Snap: Snap{Trace: true}, Traces: []Trace{sweep}}
	// The line lies along Im 0.2, which is 128 down, and five DIP under it is as
	// near as a hand points at a line.
	if v := snapAt(props, 192, 133); !nearly(v.Place().Re, 0.2) || !nearly(v.Place().Im, 0.2) {
		t.Errorf("5 DIP under the sweep reads the place %+v, want the line it is under", v.Place())
	}
	// Twenty DIP away the sweep was not what was aimed at.
	if v := snapAt(props, 192, 148); math.Abs(v.Place().Im-0.2) < 0.01 {
		t.Errorf("20 DIP under the sweep still pulls to %+v", v.Place())
	}
	// And letting go there tells the app the pulled place, which is the whole
	// point of asking for a pull.
	var view View
	tt, _, got := chartTester(320, 320, Props{
		View: &view, Snap: Snap{Trace: true}, Traces: []Trace{sweep}, Label: "Feeder",
	})
	tt.ClickAt(ui.Point{X: 192, Y: 133})
	tt.Frame()
	want := onPlane(0.2, 0.2)
	if p := got(); len(p) != 1 || !nearly(p[0].R, want.R) || !nearly(p[0].X, want.X) {
		t.Errorf("letting go on the sweep told the app %v, want the line's own %v", p, want)
	}
}

// A sweep that ran off the chart is not drawn across the gap, and the pull does
// not cross it either: a line the chart never stroked is not a line a hand was
// pointing at.
func TestNoSnapAcrossWhereASweepRunsOff(t *testing.T) {
	sweep := Trace{Points: []Z{onPlane(-0.5, 0.3), {R: -0.5}, onPlane(0.5, 0.3), onPlane(0.5, -0.3)}}
	// Where the first and third measurements would be joined the line passes at
	// 160,107; the only segment drawn is the one off at 0.5, far from here.
	v := snapAt(Props{Snap: Snap{Trace: true}, Traces: []Trace{sweep}}, 160, 107)
	if math.Abs(v.Place().Im-0.3) < 0.01 {
		t.Errorf("the sweep's gap was bridged for the pointer, reading %+v", v.Place())
	}
}

// The sweep wins while it is near at all, even where a grid crossing stands
// nearer: the net crosses itself hundreds of times and the line has to pass
// through them, so a pull that took whichever was nearer would carry the pointer
// off the sweep it was being followed along.
func TestTheSweepOutPullsBeforeTheGridDoes(t *testing.T) {
	// The 1 + j1 crossing at 192,96 lies three DIP under this sweep's line.
	sweep := Trace{Points: []Z{onPlane(0.1, 0.43), onPlane(0.3, 0.43)}}
	line := snapAt(Props{Snap: Snap{Trace: true, Grid: true}, Traces: []Trace{sweep}}, 192, 96)
	if !nearly(line.Place().Im, 0.43) {
		t.Errorf("near both, the pointer read %+v, want the sweep it is under rather than the crossing", line.Place())
	}
	// With the sweep's own pull off, the very same place is the crossing.
	net := snapAt(Props{Snap: Snap{Grid: true}, Traces: []Trace{sweep}}, 192, 96)
	if !nearly(net.Picked.R, 1) || !nearly(net.Picked.X, 1) {
		t.Errorf("with only the net asked for, the crossing reads %v", net.Picked)
	}
}

// The pull is measured on the chart's own plane, so it is the same pull on a
// chart turned to be read the other way about and on one zoomed past the box it
// stands in: what the pointer is near is what the disk shows, which is a different
// number of DIPs per unit on a disk of another size.
func TestSnapFollowsTheTurnedAndZoomedDisk(t *testing.T) {
	props := Props{Snap: Snap{Grid: true}, Rotate: 180, Scale: 2}
	// The 1 + j1 crossing, half a turn round the centre and twice the radius
	// out, is painted at 96,288. Six DIP off it is a forty-eighth of the plane.
	if v := snapAt(props, 96, 294); !nearly(v.Picked.R, 1) || !nearly(v.Picked.X, 1) {
		t.Errorf("6 DIP off the crossing a turned chart paints there reads %v", v.Picked)
	}
	// Fifteen DIP off it is past the twelve the pull is given against a disk of
	// 320, however far it would reach measured against the box's 160.
	if v := snapAt(props, 96, 303); nearly(v.Place().Im, 0.4) {
		t.Error("the pull was sized to the box the chart was measured in, not the disk it is drawn on")
	}
}

// The second net's crossings pull too, and to the place they are painted at
// rather than to the figures their curves carry: half a turn round the disk is
// where a conductance meets a susceptance, and that place is a series impedance
// of its own once it is read back off the chart.
func TestAdmittanceCrossingsPullToo(t *testing.T) {
	// Where the second net crosses 0.2 of conductance with 0.2 of susceptance,
	// which is 2.5 - j2.5 as an impedance. The impedance net's own crossings, of
	// its coarse ladder, stand nine DIP away at the nearest.
	at := func(admittance bool) View {
		return snapAt(Props{
			Snap: Snap{Grid: true},
			Grid: Grid{Density: DensityCoarse, Admittance: admittance, AdmittanceDensity: DensityStandard},
		}, 259, 203)
	}
	if v := at(true); !nearly(v.Picked.R, 2.5) || !nearly(v.Picked.X, -2.5) {
		t.Errorf("the second net's crossing reads %v, want the 2.5 - j2.5 painted there", v.Picked)
	}
	if v := at(false); nearly(v.Picked.X, -2.5) {
		t.Errorf("a chart with no second net pulled onto its crossing anyway, reading %v", v.Picked)
	}
}

// The arrows keep walking the plane rung by rung with a pull asked for, which is
// what lets a reading be stepped off a crossing rather than glued to one.
func TestArrowsWalkPastWhatThePointerSnapsTo(t *testing.T) {
	var view View
	tt, _, _ := chartTester(320, 320, Props{
		View: &view, Snap: Snap{Trace: true, Grid: true}, Label: "Feeder",
	})
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 192, Y: 96})
	tt.Frame()
	if !nearly(view.Place().Re, 0.2) {
		t.Fatalf("the pointer did not reach the crossing, reading %+v", view.Place())
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !nearly(view.Place().Re, 0.22) || !nearly(view.Place().Im, 0.4) {
		t.Errorf("one step right from a crossing reads %+v, want the step rather than the pull", view.Place())
	}
}
