package smithchart

import (
	"math"
	"sort"
)

// Circle is one of the grid's whole rings, on the chart's own plane: its
// centre and its radius in units of the disk's radius, with the axes
// pointing right and up. A view is what turns it over into a window's y.
type Circle struct {
	CX, CY, R float64
}

// Arc is the part of a circle that lies on the disk, told as the circle it
// belongs to and the two angles its ends stand at, in radians round its own
// centre, anticlockwise from the right.
type Arc struct {
	CX, CY, R float64
	From, To  float64
}

// At is the point on a ring at that angle.
func (c Circle) At(angle float64) Gamma {
	return Gamma{
		Re: c.CX + c.R*math.Cos(angle),
		Im: c.CY + c.R*math.Sin(angle),
	}
}

// Sweep is how far the arc turns from its first end to its second, said as
// the shorter way about. A reactance arc is always the shorter piece of its
// circle, since the circle it lies on has its centre off the disk; taking
// the long way would paint the arc that is outside the chart, where nothing
// passive is measured at all.
func (a Arc) Sweep() float64 {
	d := a.To - a.From
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d <= -math.Pi {
		d += 2 * math.Pi
	}
	return d
}

// At is the point a fraction of the way along the arc, from its first end at
// zero to its second at one.
func (a Arc) At(f float64) Gamma {
	return Circle{CX: a.CX, CY: a.CY, R: a.R}.At(a.From + a.Sweep()*f)
}

// ResistanceRing is the circle of points whose impedance has that real part:
// centred at (r/(1+r), 0), reaching from the open circuit at the disk's
// right edge in to the point r names. Zero resistance is the disk's own edge,
// and a negative or endless one is no circle at all, which is what the second
// answer says.
func ResistanceRing(r float64) (Circle, bool) {
	if !(r >= 0) || math.IsInf(r, 1) {
		return Circle{}, false
	}
	return Circle{CX: r / (1 + r), R: 1 / (1 + r)}, true
}

// ReactanceRing is the arc of points whose impedance has that imaginary
// part: of the circle centred at (1, 1/x) with radius 1/|x|, the piece the
// disk keeps. All of them run through the open circuit at the right edge,
// which is why no reactance is named there, and a reactance of none at all is
// the real axis rather than an arc.
func ReactanceRing(x float64) (Arc, bool) {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return Arc{}, false
	}
	cy := 1 / x
	// Where the circle meets the disk's edge again, the far end of the arc.
	end := Gamma{Re: (x*x - 1) / (x*x + 1), Im: 2 * x / (x*x + 1)}
	return Arc{
		CX:   1,
		CY:   cy,
		R:    math.Abs(cy),
		From: math.Atan2(-cy, 0),
		To:   math.Atan2(end.Im-cy, end.Re-1),
	}, true
}

// QCircle is the arc of places whose quality factor is q - the reactance
// measured against the resistance it comes with, |X| / R. Solving that for
// the chart's own plane puts every one of them on a circle centred off the
// axis above or below the matched centre, and reaching just far enough to run
// through the short circuit and the open one, which is where a reactance of
// that size is either nothing or everything. The arc handed back is the half
// above the axis, where the reactance is inductive; the capacitance of the
// same quality is its mirror. A quality of nothing at all is the axis itself,
// and of more than the chart can hold it is no arc either.
func QCircle(q float64) (Arc, bool) {
	if !(q > 0) || math.IsInf(q, 1) {
		return Arc{}, false
	}
	cy := -1 / q
	// Both ends are on the axis, one at each edge of the disk, so the arc
	// between them is the shorter way about and runs over the top.
	return Arc{
		CX:   0,
		CY:   cy,
		R:    math.Hypot(1, cy),
		From: math.Atan2(-cy, -1),
		To:   math.Atan2(-cy, 1),
	}, true
}

// QLabel is where a quality's arc is numbered: its own top, where the arc
// crosses the imaginary axis, which is the one place it is nowhere near
// another arc of the same family.
func QLabel(q float64) Gamma {
	if !(q > 0) || math.IsInf(q, 1) {
		return Gamma{}
	}
	cy := -1 / q
	return Gamma{Im: cy + math.Hypot(1, cy)}
}

// DefaultQ is the set of qualities a chart asked for none draws: the ones a
// printed chart carries its Q scale with, from a circuit barely reactive to
// one that is nearly all reactance and nothing else.
func DefaultQ() []float64 { return []float64{0.5, 1, 2, 3, 5, 10} }

// VSWRCircle is the ring of points standing that much of a reflection off the
// matched centre: |Γ| = (v − 1) / (v + 1). A ratio of one is the centre
// itself and asks for no ring, and below one there is nothing to ring.
func VSWRCircle(v float64) (Circle, bool) {
	if !(v > 1) || math.IsInf(v, 1) {
		return Circle{}, false
	}
	return Circle{R: (v - 1) / (v + 1)}, true
}

// ResistanceLabel is where a resistance ring is numbered: where it crosses
// the real axis on its way out to the short circuit. The other crossing, at
// the right edge, is where every ring passes and nothing is read there.
func ResistanceLabel(r float64) Gamma {
	return Gamma{Re: (r - 1) / (r + 1)}
}

// ReactanceLabel is where a reactance arc is numbered: at the end of it away
// from the open circuit, on the arc rather than off the chart, since every
// one of them has to be numbered where its own curve runs out.
func ReactanceLabel(x float64) Gamma {
	a, ok := ReactanceRing(x)
	if !ok {
		return Gamma{}
	}
	g := a.At(1)
	m := g.Magnitude()
	if m == 0 {
		return g
	}
	return Gamma{Re: g.Re / m * arcLabel, Im: g.Im / m * arcLabel}
}

// RimMark is one mark of the scale round the chart's edge: the angle it
// stands at, anticlockwise from the right-hand edge as Angle reads it, and
// what it is numbered where the scale is numbered at all.
type RimMark struct {
	Angle float64
	Label string
}

// The rim's own graduation, as a printed chart carries it: a mark every two
// thousandths of a wavelength, numbered every hundredth, and the angle of the
// reflection coefficient marked every two degrees, numbered every tenth.
const (
	rimStep         = 0.002
	rimLabel        = 0.01
	rimDegreesStep  = 2
	rimDegreesLabel = 10
)

// RimTicks are the marks of the wavelengths-toward-generator scale: a half
// wavelength round the disk, a mark every step and a number every label. The
// scale begins at the short circuit on the left and grows clockwise, which is
// why the angle is π with the distance taken off four times.
func RimTicks(step, label float64) []RimMark {
	return rimMarks(step, label, false)
}

// RimTicksLoad is the same scale read the other way about, toward the load:
// the very same places, numbered a half wavelength off. A printed chart, and
// vue-smith-chart, carry the two columns one inside the other at each place,
// since they are one reading said twice - 0.00 toward the generator is 0.50
// toward the load, the short circuit standing for both.
func RimTicksLoad(step, label float64) []RimMark {
	return rimMarks(step, label, true)
}

// rimMarks is the wavelengths' scale, told by which of its two readings of a
// place is written. A step with no room in it, or a scale numbered oftener
// than it is marked, is no scale at all.
func rimMarks(step, label float64, toLoad bool) []RimMark {
	if !(step > 0) || label < step {
		return nil
	}
	var out []RimMark
	for i := 0; ; i++ {
		w := float64(i) * step
		if w >= 0.5 {
			break
		}
		m := RimMark{Angle: math.Pi - 4*math.Pi*w}
		if k := w / label; math.Abs(k-math.Round(k)) < 1e-9 {
			v := math.Round(k) * label
			if toLoad {
				v = 0.5 - v
			}
			m.Label = figure(v, 2)
		}
		out = append(out, m)
	}
	return out
}

// RimDegrees is the angle of the reflection coefficient, round the edge: a
// mark every step degrees and a number every label of them, from 180 at the
// short circuit round by 90 at the top to 0 at the open circuit. It is the
// same turning as the wavelengths' scale, read in the degrees a printed chart
// prints there, and it runs the same way: the angle is what RimMark says it
// is, anticlockwise from the right-hand edge.
func RimDegrees(step, label float64) []RimMark {
	if !(step > 0) || label < step {
		return nil
	}
	var out []RimMark
	for a := 180.0; a > -180.0; a -= step {
		m := RimMark{Angle: a * math.Pi / 180}
		if k := a / label; math.Abs(k-math.Round(k)) < 1e-9 {
			m.Label = figure(math.Round(k)*label, 0)
		}
		out = append(out, m)
	}
	return out
}

// Density is how thickly a family of rings is laid out, for a caller that
// wants the ladder a chart is drawn with rather than a list of its own. The
// zero value is the one a chart has always carried, so a Density left alone
// says nothing about the rings it is asked for.
type Density int

const (
	// DensityStandard is what a printed chart names: the rings a reading is
	// worked between, and few enough to number.
	DensityStandard Density = iota
	// DensityCoarse keeps only the rings a hand can point at - the matched
	// load and a couple either side of it - for a chart drawn small, or one
	// with a sweep over it that the grid would otherwise fight.
	DensityCoarse
	// DensityFine is the ladder a measurement is read off, named as well as
	// drawn: the same values the dense net under the grid carries, so that a
	// chart can be asked to write them out instead of leaving them plain.
	DensityFine
	// DensityOff draws none of the family at all. It is a ladder rather than
	// an empty list so that switching a chart's grid off is one choice and
	// not a slice the caller has to keep apart from a missing one.
	DensityOff
)

// Resistance is the ladder of resistances a density names: the standard
// rings, the three a coarse chart keeps, the whole printed ladder, or none.
func (d Density) Resistance() []float64 {
	switch d {
	case DensityCoarse:
		return []float64{0.5, 1, 2}
	case DensityFine:
		return FineResistance()
	case DensityOff:
		return []float64{}
	}
	return DefaultResistance()
}

// Reactance is the ladder of reactances a density names. The coarse chart
// keeps the arcs either side of the matched load, which are the two it can
// point at, and the fine one runs out where an arc would be mistaken for the
// edge of the disk.
func (d Density) Reactance() []float64 {
	switch d {
	case DensityCoarse:
		return []float64{-2, -1, 1, 2}
	case DensityFine:
		return FineReactance()
	case DensityOff:
		return []float64{}
	}
	return DefaultReactance()
}

// DefaultResistance and DefaultReactance are the rings a chart whose caller
// named none draws, as a printed chart carries them. Returning a slice each
// time keeps them from being written through.
func DefaultResistance() []float64 { return []float64{0.2, 0.5, 1, 2, 5} }

func DefaultReactance() []float64 {
	return []float64{-5, -2, -1, -0.5, -0.2, 0.2, 0.5, 1, 2, 5}
}

// thinEnds is the share of each half of the axis within which a ladder is kept
// whole, measured from the matched centre outwards. Inside it the rings of a
// printed chart are as far apart as they ever are, and a reading is taken off
// them by eye; the crowding the switch is for is the tails, where every curve of
// a family is converging on one of the two ends.
const thinEnds = 0.7

// thinLevels is how many bands the tails are cut into, and so how many times the
// room a rung must leave the rung kept before it is doubled between the middle of
// the chart and its edge. One room asked of every rung would be one cut, and a
// printed chart's mesh does not stop at one line: it coarsens by stages as it is
// run out, the cells doubling and doubling again until the last of them is the
// width of a figure. The bands are counted across what thinEnds leaves, so the
// crowded tails are given up a step at a time rather than all together.
const thinLevels = 3

// thinLevel is the stage of the tails a rung standing a DIP from the centre has
// run out to: nothing while it is inside the middle the chart keeps whole, one
// for the first band past it, and one more for each band after that. A rung
// standing on the edge itself is in the last of the stages rather than past it.
func thinLevel(a, reach float64) int {
	zone := reach * thinEnds
	band := reach - zone
	if reach <= 0 || band <= 0 || a < zone {
		return 0
	}
	level := int((a - zone) / band * thinLevels)
	if level > thinLevels-1 {
		return thinLevels - 1
	}
	return level
}

// thinRoom is how far a rung standing a DIP from the centre must clear the rung
// kept before it: the chart's own figure of room, doubled once for each stage of
// the tails it has run out to.
func thinRoom(a, reach float64, gap float32) float64 {
	return float64(gap) * float64(int(1)<<thinLevel(a, reach))
}

// thinLadder cuts a family's crowded ends out of its ladder. Every ring of a
// family runs through the open circuit, and the ones beyond the matched point
// close back on the short circuit, so a ladder denser than the handful a printed
// chart names is a wall of ink at the two ends of the axis: rungs whose widest
// separation is less than the room the chart asks of the stage they have run out
// to can be neither pointed at nor read. (cross) is where a rung meets the real
// axis, as a signed share of the disk's radius - the widest it ever stands from
// the rung beside it, and the place it is numbered - and (group) is which crowd
// it belongs to, which is the end of the axis it runs out at and, for the arcs,
// which side of the axis it is drawn on: a curve and its mirror meet the axis at
// the very same place without lying on one another. The ladder is walked outwards
// from the matched centre, so the further rung of a crowded pair is the one given
// up, and the room it is asked for is its own.
//
// Each stage of the tails then begins again where the crowding reached it, the way
// a printed mesh does: the first rung to stand in a new stage is drawn at that
// stage's boundary rather than a stage's room past it, needing only the room the
// chart asks of lines anywhere. Were it asked for the doubled room of its own
// stage, the stage would open with a gap wider than the cells it is made of and
// the coarsening would read as two meshes that never meet. Within a stage the rule
// stays the greedy one - every rung after its first must clear the stage's own
// room, which is what makes the density fall by stages rather than stop at one
// boundary. What is kept stays in the order it was listed, being the order the
// curves are drawn and numbered in.
func thinLadder(vals []float64, reach, gap float32, cross func(float64) float64, group func(float64) int) []float64 {
	at := make([]float64, len(vals))
	order := make([]int, len(vals))
	for i, v := range vals {
		at[i] = cross(v) * float64(reach)
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return math.Abs(at[order[i]]) < math.Abs(at[order[j]])
	})
	zone := float64(reach) * thinEnds
	span := float64(reach)
	keep := make([]bool, len(vals))
	last := map[int]float64{}
	stage := map[int]int{}
	for _, i := range order {
		g := group(vals[i])
		a := math.Abs(at[i])
		level := thinLevel(a, span)
		prev, seen := last[g]
		room := thinRoom(a, span, gap)
		switch {
		case !seen, a < zone:
			room = 0
		case level > stage[g]:
			room = float64(gap)
		}
		if seen && math.Abs(at[i]-prev) < room {
			continue
		}
		keep[i], last[g], stage[g] = true, at[i], level
	}
	out := make([]float64, 0, len(vals))
	for i, v := range vals {
		if keep[i] {
			out = append(out, v)
		}
	}
	return out
}

// thinResistance is the ladder cut back at both ends, measured where a ring of r
// crosses the axis at (r−1)/(r+1).
func thinResistance(vals []float64, reach, gap float32) []float64 {
	return thinLadder(vals, reach, gap, func(r float64) float64 {
		return (r - 1) / (r + 1)
	}, func(r float64) int {
		if r < 1 {
			return -1
		}
		return 1
	})
}

// thinReactance is the same for the arcs, whose circle meets the axis away from
// the open circuit at (x²−1)/(x²+1), which is again where the arc runs out and
// where it is numbered. An inductance and the capacitance of the same size are
// thinned each for itself, being drawn on opposite sides of the axis.
func thinReactance(vals []float64, reach, gap float32) []float64 {
	return thinLadder(vals, reach, gap, func(x float64) float64 {
		return (x*x - 1) / (x*x + 1)
	}, func(x float64) int {
		g := 0
		if x < 0 {
			g++
		}
		if math.Abs(x) > 1 {
			g += 2
		}
		return g
	})
}
