package smithchart

import (
	"math"
	"sort"
	"testing"
)

// The two ends of the axis are where a family of curves converges, and a dense
// ladder is a wall of ink out there. Thinning gives up the rungs no hand can
// point at, leaves the middle of the chart as it was tabled, and says nothing at
// all on a disk with room for the whole ladder.
func TestThinningCutsTheEndsAndKeepsTheMiddle(t *testing.T) {
	gap := figureGap(flatPalette())
	const reach = 117.0 // the disk a 320 DIP box leaves once the rim has its room
	cross := func(r float64) float64 { return (r - 1) / (r + 1) * reach }
	full, kept := FineResistance(), thinResistance(FineResistance(), reach, gap)
	if len(kept) >= len(full) {
		t.Fatalf("thinning left all %d rungs standing, so it cut nothing", len(full))
	}
	// The middle is where a reading is taken, and its rungs are the ones a printed
	// chart is meant to be read between: half a radius out from the matched point,
	// no two of them are crowded, and thinning that reaches in this far is a shorter
	// ladder rather than a chart thinned at its ends.
	for _, v := range full {
		if math.Abs(cross(v)) < reach/2 && !has(kept, v) {
			t.Errorf("thinning dropped the resistance %v, %v DIP from the centre", v, math.Abs(cross(v)))
		}
	}
	// What stands past the zone clears the rung kept before it by the room the chart
	// asks of the stage it has itself run out to - except where a stage begins, which
	// is asked only for the room the chart wants of lines anywhere. Two rings nearer
	// than that are one line, and one of them is ink for nothing.
	for _, toward := range []float64{-1, 1} {
		prev, stage := math.NaN(), 0
		var before float64
		for _, v := range kept {
			a := math.Abs(cross(v))
			if math.Signbit(toward) != math.Signbit(cross(v)) || a < reach*thinEnds {
				continue
			}
			room := float64(gap)
			if level := thinLevel(a, reach); level == stage {
				room = thinRoom(a, reach, gap)
			} else {
				stage = level
			}
			if !math.IsNaN(prev) && math.Abs(cross(v)-prev) < room {
				t.Errorf("rungs %v and %v stand %.2f DIP apart toward %v, within the %v the stage asks",
					before, v, math.Abs(cross(v)-prev), toward, room)
			}
			prev, before = cross(v), v
		}
	}
	// The matched ring every reading is squared against survives, and the order the
	// ladder was listed in is kept, being the order it is drawn and numbered in.
	if !has(kept, 1) {
		t.Error("thinning dropped the matched resistance")
	}
	for i := 1; i < len(kept); i++ {
		if kept[i] <= kept[i-1] {
			t.Errorf("thinning left %v after %v, so the ladder is no longer in order", kept[i], kept[i-1])
		}
	}
	// Twice is once: a chart is rebuilt for every frame, and one that thinned
	// itself a rung further each time would end up with no net at all.
	if again := thinResistance(kept, reach, gap); !sameLadder(again, kept) {
		t.Errorf("thinning twice leaves %v, want what the first pass kept", again)
	}
	// And a disk with room for the ladder is left alone entirely, which is what
	// makes the switch cost nothing on a chart drawn large.
	if wide := thinResistance(full, 4000, gap); !sameLadder(wide, full) {
		t.Errorf("on a disk of 4000 DIP the ladder thinned to %v, want every rung kept", wide)
	}
}

// The arcs are thinned by the same rule, and their two halves each for
// themselves: an inductance and the capacitance of the same size run out at one
// and the same place on the axis, drawn on opposite sides of it, so neither is
// ever given up for the other.
func TestThinningArcsKeepsBothHalvesOfTheLadder(t *testing.T) {
	gap := figureGap(flatPalette())
	const reach = 117.0
	cross := func(x float64) float64 { return (x*x - 1) / (x*x + 1) * reach }
	full, kept := FineReactance(), thinReactance(FineReactance(), reach, gap)
	if len(kept) >= len(full) {
		t.Fatalf("thinning left all %d arcs standing, so it cut nothing", len(full))
	}
	standing := map[float64]bool{}
	for _, v := range kept {
		standing[v] = true
	}
	for _, v := range kept {
		if !standing[-v] {
			t.Errorf("thinning kept the arc %v and gave up its mirror", v)
		}
	}
	for _, v := range full {
		if math.Abs(cross(v)) < reach/2 && !standing[v] {
			t.Errorf("thinning dropped the reactance %v, %v DIP from the centre", v, math.Abs(cross(v)))
		}
	}
	// Each of the four crowds - the two ends of the axis on either side of it -
	// keeps the room its own stage asks for, save where a stage begins, which is
	// asked for the chart's one figure of room.
	for _, half := range []float64{-1, 1} {
		for _, toward := range []float64{-1, 1} {
			prev, stage := math.NaN(), 0
			var before float64
			for _, v := range kept {
				a := math.Abs(cross(v))
				if math.Signbit(half) != math.Signbit(v) || math.Signbit(toward) != math.Signbit(cross(v)) ||
					a < reach*thinEnds {
					continue
				}
				room := float64(gap)
				if level := thinLevel(a, reach); level == stage {
					room = thinRoom(a, reach, gap)
				} else {
					stage = level
				}
				if !math.IsNaN(prev) && math.Abs(cross(v)-prev) < room {
					t.Errorf("arcs %v and %v stand %.2f DIP apart, within the %v the stage asks",
						before, v, math.Abs(cross(v)-prev), room)
				}
				prev, before = cross(v), v
			}
		}
	}
}

// Thinning is asked for and never assumed: a chart that says nothing about it
// draws the whole ladder it was given, and one that says so cuts it on both of
// its nets, the second being the first held the other way.
func TestThinningIsAskedForAndReachesBothNets(t *testing.T) {
	pal := flatPalette()
	d := disk{CX: 160, CY: 160, R: 40} // a disk too small for the ladder on it
	plain := newChart(Props{Grid: Grid{Density: DensityFine}})
	if got := plain.resistance(pal, d); !sameLadder(got, FineResistance()) {
		t.Errorf("a chart that said nothing about thinning draws %d rungs, want the whole ladder", len(got))
	}
	if got := plain.reactance(pal, d); !sameLadder(got, FineReactance()) {
		t.Errorf("a chart that said nothing about thinning draws %d arcs, want the whole ladder", len(got))
	}
	thin := newChart(Props{Grid: Grid{Density: DensityFine, Thin: true, Admittance: true, AdmittanceDensity: DensityFine}})
	if got := thin.resistance(pal, d); len(got) >= len(FineResistance()) {
		t.Errorf("a chart asked to thin its rings drew %d of them, want the crowded ends cut", len(got))
	}
	if got := thin.reactance(pal, d); len(got) >= len(FineReactance()) {
		t.Errorf("a chart asked to thin its arcs drew %d of them, want the crowded ends cut", len(got))
	}
	if got := thin.admittanceResistance(pal, d); len(got) >= len(FineResistance()) {
		t.Errorf("the second net drew %d rings on a chart asked to thin them", len(got))
	}
	if got := thin.admittanceReactance(pal, d); len(got) >= len(FineReactance()) {
		t.Errorf("the second net drew %d arcs on a chart asked to thin them", len(got))
	}
	// A ladder the caller named is thinned as readily as one the density picked,
	// since the crowding is a property of the values either way.
	listed := newChart(Props{Grid: Grid{Resistance: FineResistance(), Thin: true}})
	if got := listed.resistance(pal, d); len(got) >= len(FineResistance()) {
		t.Errorf("a chart given its own ladder thinned none of it: %v", got)
	}
}

// Thinning is a scale and not one cut: the room a rung must leave the rung kept
// before it is doubled once for each stage of the tails it has run out to, so the
// mesh coarsens by steps toward the two ends the way a printed one does. What says
// so is the rung a single figure of room would have left standing and its own
// stage gives up - without any of those the grading is only the one boundary it
// replaced, drawn in more places.
func TestThinningGradesTheRoomByStages(t *testing.T) {
	gap := figureGap(flatPalette())
	const reach = 117.0
	cross := func(r float64) float64 { return (r - 1) / (r + 1) * reach }
	// The first band asks for the chart's own figure of room and the last for it
	// doubled as many times as there are bands, the rung standing on the edge
	// itself being in the last of them rather than past it.
	if got := thinRoom(reach*thinEnds, reach, gap); got != float64(gap) {
		t.Errorf("the first band asks for %v, want one figure of room", got)
	}
	if got := thinRoom(reach, reach, gap); got != float64(gap)*(1<<(thinLevels-1)) {
		t.Errorf("the last band asks for %v, want %v", got, float64(gap)*(1<<(thinLevels-1)))
	}
	kept := thinResistance(FineResistance(), reach, gap)
	cut := 0
	for _, v := range FineResistance() {
		a := math.Abs(cross(v))
		if has(kept, v) || a < reach*thinEnds {
			continue
		}
		// The rung kept before it is the one the walk had reached on the same side
		// of the centre, the curve and its mirror being asked for each for itself.
		near := cross(v) < 0
		prev := math.Inf(-1)
		for _, k := range kept {
			if (cross(k) < 0) != near {
				continue
			}
			if ka := math.Abs(cross(k)); ka <= a && ka > prev {
				prev = ka
			}
		}
		if room := thinRoom(a, reach, gap); a-prev >= float64(gap) && a-prev < room {
			cut++
		}
	}
	if cut == 0 {
		t.Error("nothing is given up for the room of its stage, so the tails are cut once rather than graded")
	}
}

// Grading is a scale and not a wall: each stage of the tails begins afresh, at the
// first rung that reaches it, needing only the room the chart asks of lines
// anywhere. Asked to clear the doubled room of the stage it opens, that rung would
// stand a stage's room past the boundary and leave a gap wider than the cells the
// stage is made of - two meshes that never meet rather than one coarsening into
// the other.
func TestThinningRestartsEachStage(t *testing.T) {
	gap := figureGap(flatPalette())
	const reach = 117.0
	cross := func(r float64) float64 { return (r - 1) / (r + 1) * reach }
	full, kept := FineResistance(), thinResistance(FineResistance(), reach, gap)
	standing := map[float64]bool{}
	for _, v := range kept {
		standing[v] = true
	}
	for _, toward := range []float64{-1, 1} {
		// The whole ladder walked outwards from the zone, one end of the axis at a time.
		tail := []float64{}
		for _, v := range full {
			if math.Signbit(toward) == math.Signbit(cross(v)) && math.Abs(cross(v)) >= reach*thinEnds {
				tail = append(tail, v)
			}
		}
		sort.Slice(tail, func(i, j int) bool {
			return math.Abs(cross(tail[i])) < math.Abs(cross(tail[j]))
		})
		opened, stage := 0, 0
		prev := math.Inf(-1)
		for _, v := range tail {
			a, level := math.Abs(cross(v)), thinLevel(math.Abs(cross(v)), reach)
			if standing[v] {
				if level > stage {
					opened++
				}
				prev, stage = a, level
				continue
			}
			// A rung given up as a stage opens was given up because there was no room at
			// the place the stage opens at, never because the stage asks more room of
			// itself than the chart asks anywhere.
			if level > stage && a-prev >= float64(gap) {
				t.Errorf("the ladder gives up %v, which opens stage %d %.2f DIP past the rung kept before it: the stage should begin where it is, not a stage's room on",
					v, level, a-prev)
			}
		}
		if opened == 0 {
			t.Errorf("toward %v no stage opens on a rung of its own, so the tails are still cut once", toward)
		}
	}
}
