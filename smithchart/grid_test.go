package smithchart

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// A ring is drawn so that a measurement can be read off it, which is only
// true if every place on it reads back the value it is drawn for.
func TestRingsReadBackWhatTheyAreNamed(t *testing.T) {
	for _, r := range DefaultResistance() {
		c, ok := ResistanceRing(r)
		if !ok {
			t.Fatalf("no ring for a resistance of %v", r)
		}
		// Away from the point the circle touches the edge, where the open
		// circuit is and no resistance at all is measured.
		for _, at := range []float64{math.Pi / 4, math.Pi / 2, math.Pi, 3 * math.Pi / 2, 7 * math.Pi / 4} {
			g := c.At(at)
			if !g.Inside() {
				t.Errorf("resistance %v, a quarter of the way round: %v is off the disk", r, g)
				continue
			}
			if z := g.Z(); math.Abs(z.R-r) > 1e-9*math.Max(1, r) {
				t.Errorf("resistance %v's ring reads %v at %v", r, z.R, g)
			}
		}
	}
	for _, x := range DefaultReactance() {
		a, ok := ReactanceRing(x)
		if !ok {
			t.Fatalf("no arc for a reactance of %v", x)
		}
		for i := range 19 {
			g := a.At(float64(i+1) / 20)
			if !g.Inside() {
				t.Errorf("reactance %v: %v is off the disk", x, g)
				continue
			}
			if z := g.Z(); math.Abs(z.X-x) > 1e-9*math.Abs(x) {
				t.Errorf("reactance %v's arc reads %v at %v", x, z.X, g)
			}
		}
		// Its ends are where the disk keeps it: at the open circuit the arc
		// starts, and at the edge it is numbered.
		if start := a.At(0); !nearly(start.Re, 1) || !nearly(start.Im, 0) {
			t.Errorf("reactance %v's arc begins at %v, not the open circuit", x, start)
		}
		if m := a.At(1).Magnitude(); math.Abs(m-1) > 1e-12 {
			t.Errorf("reactance %v's arc ends %v from the centre, off the edge", x, m)
		}
	}
}

// A reactance circle's centre is always off the disk, so the piece of it the
// chart keeps is the shorter of the two arcs between its crossings. Run the
// other way about, the arc drawn is the one outside the chart - and the same
// curve, the same ends and the same values read back from it, since a whole
// circle is the locus of that reactance. Only the picture is wrong.
func TestReactanceArcTakesTheShorterWayRound(t *testing.T) {
	for _, x := range DefaultReactance() {
		a, _ := ReactanceRing(x)
		sweep := a.Sweep()
		if math.Abs(sweep) >= math.Pi {
			t.Errorf("reactance %v sweeps %v, which is no arc on the disk", x, sweep)
		}
		// An inductance is above the axis and a capacitance below it, which
		// is the one thing a mirrored arc cannot be argued into.
		for i := range 9 {
			g := a.At(float64(i+1) / 10)
			if g.Im*x <= 0 {
				t.Errorf("reactance %v's arc is under the axis at %v", x, g)
				break
			}
		}
		// The middle of the arc is the furthest it reaches into the chart,
		// and must be well inside rather than on the way round the back.
		mid := a.At(0.5)
		if m := mid.Magnitude(); m > 0.99 {
			t.Errorf("reactance %v's arc turns through %v, off the edge of the disk", x, mid)
		}
	}
}

// A path holds no arc command, so an arc is cut into up to four cubic
// curves. The middle of each is where the circle it stands for says it
// should be: a control point pushed the wrong way along the tangent bulges
// the curve, and every ring in the grid would show it.
func TestArcCurvesKeepToTheCircleTheyStandFor(t *testing.T) {
	check := func(cx, cy, r, from, sweep float64, name string) {
		want := int(math.Ceil(math.Abs(sweep) / (math.Pi / 2)))
		if want < 1 {
			want = 1
		}
		got := 0
		forSeg(cx, cy, r, from, sweep, func(p0, c1, c2, p3 Gamma) {
			got++
			at := cubicAt(p0, c1, c2, p3, 0.5)
			mid := bisect(cx, cy, r, p0, p3)
			if d := math.Hypot(at.Re-mid.Re, at.Im-mid.Im); d > r*1e-3 {
				t.Errorf("%s: a curve's middle is %v off the circle, in %d curves", name, d, got)
			}
		})
		if got != want {
			t.Errorf("%s is cut into %d curves, want %d", name, got, want)
		}
	}
	for _, x := range DefaultReactance() {
		a, _ := ReactanceRing(x)
		check(a.CX, a.CY, a.R, a.From, a.Sweep(), formatValue(x))
	}
	for _, r := range DefaultResistance() {
		c, _ := ResistanceRing(r)
		check(c.CX, c.CY, c.R, 0, 2*math.Pi, formatValue(r))
	}
	// The disk's own edge is four curves apiece, which is as close as a path
	// gets to a circle: it has to reach the radius it is stroked at, or every
	// point read off the chart is a little way in from where it is painted.
	var worst float64
	forSeg(0, 0, 1, 0, 2*math.Pi, func(p0, c1, c2, p3 Gamma) {
		for _, f := range []float64{0.2, 0.5, 0.8} {
			if d := math.Abs(cubicAt(p0, c1, c2, p3, f).Magnitude() - 1); d > worst {
				worst = d
			}
		}
	})
	if worst > 1e-3 {
		t.Errorf("the disk's edge runs %v of its radius off the circle", worst)
	}
	// And a whole ring is cut into four, no more.
	if n := curveCount(0, 0, 1, 0, 2*math.Pi); n != 4 {
		t.Errorf("a ring is cut into %d curves, want four", n)
	}
}

// curveCount is how many cubic curves an arc is cut into.
func curveCount(cx, cy, r, from, sweep float64) int {
	n := 0
	forSeg(cx, cy, r, from, sweep, func(Gamma, Gamma, Gamma, Gamma) { n++ })
	return n
}

// No ring is drawn for a value that has no ring: what would come out of the
// mapping as nothing, or as an endless curve, is said instead as none at all,
// which is what keeps a NaN off the path.
func TestNoRingForAValueThatIsNone(t *testing.T) {
	if _, ok := ResistanceRing(-1); ok {
		t.Error("a negative resistance rings the chart")
	}
	if _, ok := ResistanceRing(math.NaN()); ok {
		t.Error("no resistance rings the chart")
	}
	if _, ok := ResistanceRing(math.Inf(1)); ok {
		t.Error("an endless resistance rings the chart")
	}
	if _, ok := ReactanceRing(0); ok {
		t.Error("no reactance is an arc rather than the axis")
	}
	if _, ok := ReactanceRing(math.Inf(1)); ok {
		t.Error("an endless reactance is an arc")
	}
	if _, ok := VSWRCircle(1); ok {
		t.Error("a matched load is a ring rather than the centre")
	}
	if _, ok := VSWRCircle(0.4); ok {
		t.Error("a ratio below one rings the chart")
	}
	// A resistance of none at all is the edge itself, which is drawn, and
	// its number is the short circuit.
	c, ok := ResistanceRing(0)
	if !ok || c.R != 1 || c.CX != 0 {
		t.Errorf("a dead short rings %v, want the disk's own edge", c)
	}
	if g := ResistanceLabel(0); !nearly(g.Re, -1) {
		t.Errorf("the short is numbered at %v", g)
	}
}

// The rim's scale is the same mapping as the readings: a mark numbered at
// one place has to be read back from that place. Its graduation is the one a
// printed chart carries, so the counts are the printed chart's too.
func TestRimScaleMarksAndNumbers(t *testing.T) {
	marks := RimTicks(rimStep, rimLabel)
	if len(marks) != 250 {
		t.Fatalf("the scale carries %d marks, want one every 0.002 of a half wavelength", len(marks))
	}
	// It begins at the short circuit, at the left-hand edge.
	if marks[0].Label != "0.00" {
		t.Errorf("the scale begins at %q", marks[0].Label)
	}
	if g := At(marks[0].Angle, 1); !nearly(g.Re, -1) {
		t.Errorf("the first mark stands at %v, not the short circuit", g)
	}
	numbered := 0
	for _, m := range marks {
		if m.Label == "" {
			continue
		}
		numbered++
		want, err := strconv.ParseFloat(strings.Replace(m.Label, minus, "-", 1), 64)
		if err != nil {
			t.Fatalf("the scale is numbered %q", m.Label)
		}
		if got := WavelengthsToGenerator(At(m.Angle, 1)); math.Abs(got-want) > 1e-12 {
			t.Errorf("the mark numbered %s reads back as %v", m.Label, got)
		}
	}
	if numbered != 50 {
		t.Errorf("the scale numbers %d of its marks, want one every 0.01", numbered)
	}
	// A scale with no room between its marks, or with the numbers further
	// apart than the marks, says nothing at all.
	if len(RimTicks(0, 0.1)) != 0 {
		t.Error("a scale of no step marks the rim")
	}
	if len(RimTicks(0.2, 0.1)) != 0 {
		t.Error("a scale numbered oftener than it is marked")
	}
}

// A ring is numbered where it is read: a resistance where its own curve
// crosses the axis on the way out to the short circuit, and a reactance at
// the end away from the open circuit, on the arc rather than off the chart.
func TestRingsAreNumberedWhereTheyAreRead(t *testing.T) {
	for _, r := range DefaultResistance() {
		got, want := ResistanceLabel(r), FromZ(Z{R: r})
		if !nearly(got.Re, want.Re) || !nearly(got.Im, want.Im) {
			t.Errorf("resistance %v is numbered at %v, where its own value stands", r, got)
		}
	}
	for _, x := range DefaultReactance() {
		a, _ := ReactanceRing(x)
		g := ReactanceLabel(x)
		if m := g.Magnitude(); m >= 1 || m < 0.8 {
			t.Errorf("reactance %v is numbered %v out, off the arc it names", x, m)
		}
		// On the line from the centre out through the arc's far end.
		end := a.At(1)
		if d := end.Re*g.Im - end.Im*g.Re; math.Abs(d) > 1e-12 {
			t.Errorf("reactance %v is numbered aside from its own arc", x)
		}
	}
}

// A density is a ladder rather than a list, which is what lets a caller plain
// or busy a chart with one choice. The zero value says nothing rather than
// fewest, so a chart drawn by an app that never thought about it keeps the
// rings it has always kept.
func TestDensityLaddersGetPlainerAndBusier(t *testing.T) {
	if got := DensityStandard.Resistance(); !sameLadder(got, DefaultResistance()) {
		t.Errorf("the standard resistance ladder is %v, want what a chart has always carried", got)
	}
	if got := DensityStandard.Reactance(); !sameLadder(got, DefaultReactance()) {
		t.Errorf("the standard reactance ladder is %v, want what a chart has always carried", got)
	}
	// The coarse chart keeps what a hand can point at: the matched load and a
	// couple of rings and arcs either side of it.
	if got := DensityCoarse.Resistance(); !sameLadder(got, []float64{0.5, 1, 2}) {
		t.Errorf("a coarse chart draws %v of its resistance rings", got)
	}
	if got := DensityCoarse.Reactance(); !sameLadder(got, []float64{-2, -1, 1, 2}) {
		t.Errorf("a coarse chart draws %v of its reactance arcs", got)
	}
	// The fine one is the ladder the dense net under the grid is drawn with,
	// so that a chart can be asked to write out its own finest lines.
	if got := DensityFine.Resistance(); !sameLadder(got, FineResistance()) {
		t.Errorf("a fine chart draws %v, want the ladder its dense net carries", got)
	}
	if got := DensityFine.Reactance(); !sameLadder(got, FineReactance()) {
		t.Errorf("a fine chart draws %v of its arcs, want the ladder its dense net carries", got)
	}
	// Off draws none of the family, and says so with an empty ladder rather
	// than a missing one: a nil here would be read as "the caller named none"
	// and fall back to the standard rings.
	if got := DensityOff.Resistance(); got == nil || len(got) != 0 {
		t.Errorf("a grid switched off returns %v, want a list that is empty rather than none", got)
	}
	if got := DensityOff.Reactance(); got == nil || len(got) != 0 {
		t.Errorf("a grid switched off returns %v of its arcs, want a list that is empty", got)
	}
	for _, d := range []Density{DensityStandard, DensityCoarse, DensityFine, DensityOff} {
		for _, v := range d.Resistance() {
			if _, ok := ResistanceRing(v); !ok {
				t.Errorf("density %v asks for a resistance of %v, which has no ring", d, v)
			}
		}
		for _, v := range d.Reactance() {
			if _, ok := ReactanceRing(v); !ok {
				t.Errorf("density %v asks for a reactance of %v, which has no arc", d, v)
			}
		}
	}
}

// sameLadder says two ladders name the same values in the same order, which is
// what a chart drawn from either looks like.
func sameLadder(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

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
	// asks of the stage it has itself run out to. Two rings nearer than that are one
	// line, and one of them is ink for nothing.
	for _, toward := range []float64{-1, 1} {
		prev := math.NaN()
		var before float64
		for _, v := range kept {
			if math.Signbit(toward) != math.Signbit(cross(v)) || math.Abs(cross(v)) < reach*thinEnds {
				continue
			}
			if room := thinRoom(math.Abs(cross(v)), reach, gap); !math.IsNaN(prev) && math.Abs(cross(v)-prev) < room {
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
	// keeps the room its own stage asks for.
	for _, half := range []float64{-1, 1} {
		for _, toward := range []float64{-1, 1} {
			prev := math.NaN()
			var before float64
			for _, v := range kept {
				if math.Signbit(half) != math.Signbit(v) || math.Signbit(toward) != math.Signbit(cross(v)) ||
					math.Abs(cross(v)) < reach*thinEnds {
					continue
				}
				if room := thinRoom(math.Abs(cross(v)), reach, gap); !math.IsNaN(prev) && math.Abs(cross(v)-prev) < room {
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

// A quality is the reactance read against the resistance that comes with it,
// so its arc is only worth drawing if every place on it gives that ratio back
// - and it ends at the short circuit and the open one, which are the two
// places a line is known to be nothing but reactance or nothing but loss.
func TestQArcsReadBackTheirQuality(t *testing.T) {
	for _, q := range DefaultQ() {
		a, ok := QCircle(q)
		if !ok {
			t.Fatalf("no arc for a quality of %v", q)
		}
		for i := range 19 {
			g := a.At(float64(i+1) / 20)
			if !g.Inside() {
				t.Errorf("quality %v: %v is off the disk", q, g)
				continue
			}
			if z := g.Z(); math.Abs(math.Abs(z.X)/z.R-q) > 1e-9*q {
				t.Errorf("quality %v's arc reads %v of a quality at %v", q, math.Abs(z.X)/z.R, g)
			}
		}
		// Its ends stand on the axis, one at each edge of the disk, and the
		// arc is the shorter way about between them - over the top, where the
		// reactance is inductive.
		if end := a.At(0); !nearly(end.Re, -1) || !nearly(end.Im, 0) {
			t.Errorf("quality %v's arc begins at %v, not the short circuit", q, end)
		}
		if end := a.At(1); !nearly(end.Re, 1) || !nearly(end.Im, 0) {
			t.Errorf("quality %v's arc ends at %v, not the open circuit", q, end)
		}
		if top := a.At(0.5); top.Im <= 0 {
			t.Errorf("quality %v's arc runs under the axis it is drawn above", q)
		}
		// The capacitance of the same quality is the arc's own mirror, so the
		// chart needs no second family of curves for it.
		if z := a.At(0.5).Z(); math.Abs(math.Abs(z.X)/z.R-q) > 1e-9*q || z.X < 0 {
			t.Errorf("quality %v's arc runs the wrong way about its axis", q)
		}
		mirror := Arc{CX: a.CX, CY: -a.CY, R: a.R, From: -a.To, To: -a.From}
		if z := mirror.At(0.5).Z(); math.Abs(math.Abs(z.X)/z.R-q) > 1e-9*q || z.X > 0 {
			t.Errorf("quality %v's mirrored arc reads %v of a capacitive quality", q, z)
		}
		// It is numbered at the arc's own top, which is where it crosses the
		// imaginary axis and nowhere near another arc of the family.
		label := QLabel(q)
		if !nearly(label.Re, 0) || label.Im <= 0 || !label.Inside() {
			t.Errorf("quality %v is numbered at %v, off the top of its own arc", q, label)
		}
		if z := label.Z(); math.Abs(math.Abs(z.X)/z.R-q) > 1e-9*q {
			t.Errorf("quality %v is numbered %v away from its own reading", q, math.Abs(z.X)/z.R)
		}
		// A thicker arc sits closer to the edge, so the family cannot overlap
		// the numbers it is written beside.
		if q != DefaultQ()[0] && QLabel(q).Im <= QLabel(prevQ(q)).Im {
			t.Errorf("quality %v is numbered no further out than the one below it", q)
		}
	}
	// A quality of none at all is the axis rather than an arc, and one beyond
	// number is nothing the chart can hold.
	if _, ok := QCircle(0); ok {
		t.Error("no quality is an arc rather than the axis")
	}
	if _, ok := QCircle(math.Inf(1)); ok {
		t.Error("an endless quality is an arc")
	}
	if g := QLabel(math.Inf(1)); g != (Gamma{}) {
		t.Errorf("an endless quality is numbered at %v", g)
	}
}

// prevQ is the quality a printed chart lays just inside the one asked for,
// which is the order DefaultQ names its ladder in.
func prevQ(q float64) float64 {
	set := DefaultQ()
	for i, v := range set {
		if v == q && i > 0 {
			return set[i-1]
		}
	}
	return q
}

// cubicAt is the curve a, b, c, d comes to at that share of its own run.
func cubicAt(p0, c1, c2, p3 Gamma, t float64) Gamma {
	u := 1 - t
	a := u * u * u
	b := 3 * u * u * t
	c := 3 * u * t * t
	d := t * t * t
	return Gamma{
		Re: a*p0.Re + b*c1.Re + c*c2.Re + d*p3.Re,
		Im: a*p0.Im + b*c1.Im + c*c2.Im + d*p3.Im,
	}
}

// bisect is the point on a circle halfway between two others of it, told
// without the angles they stand at - which is the same thing as the middle
// of the short way between them, brought back out to the radius.
func bisect(cx, cy, r float64, a, b Gamma) Gamma {
	mx := (a.Re - cx + b.Re - cx) / 2
	my := (a.Im - cy + b.Im - cy) / 2
	d := math.Hypot(mx, my)
	if d == 0 {
		return Gamma{Re: cx + r, Im: cy}
	}
	return Gamma{Re: cx + mx/d*r, Im: cy + my/d*r}
}
