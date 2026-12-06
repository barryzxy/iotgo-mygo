package smithchart

import "math"

// Snap says what the pointer is pulled onto when it lands close to it. Left at
// none, which is what a chart has always done, the reading is the plain place
// the pointer stands - which is what a chart used as an instrument wants, since
// a reading that is not the one under the cursor is a reading nobody asked for.
//
// The two pulls are the same size, that size being the room the chart's
// smallest figures are written at. It is the distance a hand aiming at a line,
// or at where two of them cross, works to: nearer than it the person was
// pointing at the line, further they were pointing at the place.
type Snap struct {
	// Trace pulls the pointer onto the sweep it is passing over, at a place on
	// the line between two measurements rather than onto a measurement itself,
	// since a sweep is read as that line.
	Trace bool
	// Grid pulls the pointer onto the crossing of two named curves, which is
	// the impedance those two figures say together. Only the curves the chart
	// is drawn for are crossed, so a net thinned at the crowded ends snaps to
	// what the disk shows rather than to the ladder that was cut from it, and
	// the dense net under either is no target: nothing numbers its crossings,
	// so the pull would land on a value nobody wrote down. The second net's
	// crossings are targets of their own, and are read back as the impedance
	// that place on the disk stands for, which is how every reading on the
	// chart is said.
	Grid bool
}

// snapRoom is how far off a line or a crossing the pointer may stand and still
// be pulled onto it, in DIPs.
func snapRoom(pal Palette) float32 { return pal.SmallSize }

// snap is what the pointer reads with a pull asked for: the place it was over,
// moved onto the sweep or the crossing it is nearest. Everything is measured on
// the chart's own plane, where turning the disk and zooming the box both change
// how many DIPs a unit is worth rather than how far apart two places are, so the
// pull is the same size however the chart is held and however large it is drawn.
//
// The sweep is looked for first and wins while it is near at all. A trace is the
// caller's own data and only a few lines of it; the net crosses itself hundreds
// of times, so a pull that took whichever stood nearer would let a grid crossing
// carry the pointer off the line it was being followed along.
func (ch *chart) snap(g Gamma) Gamma {
	d := ch.view.disk
	if d.R <= 0 || (!ch.props.Snap.Trace && !ch.props.Snap.Grid) {
		return g
	}
	room := float64(snapRoom(ch.view.pal)) / float64(d.R)
	if best, ok := ch.snapTrace(g, room); ok {
		return best
	}
	if best, ok := ch.snapCrossings(g, room); ok {
		return best
	}
	return g
}

// snapTrace is the place on a sweep nearest the pointer, and whether any of the
// sweep was near enough to be pulled to. The line is walked as it is painted -
// from one measurement to the next, and broken wherever one of them ran off the
// chart - so a pull never lands on a segment that was never drawn.
func (ch *chart) snapTrace(g Gamma, room float64) (Gamma, bool) {
	if !ch.props.Snap.Trace {
		return Gamma{}, false
	}
	var best Gamma
	bestd, found := room, false
	for _, tr := range ch.props.Traces {
		var prev Gamma
		open := true
		for _, z := range tr.Points {
			p := FromZ(z)
			if !p.Inside() {
				open = true
				continue
			}
			if !open {
				if d, q := nearLine(prev, p, g); d <= bestd {
					best, bestd, found = q, d, true
				}
			}
			prev, open = p, false
		}
	}
	return best, found
}

// nearLine is how far a place stands from the line between two others, and the
// place on that line it is nearest to. The ends of the line are kept: a pointer
// beyond a sweep's first or last measurement is pulled back onto it rather than
// onto the line run out past the data, because what is drawn stops there and
// past it the chart is holding no measurement to read.
func nearLine(a, b, p Gamma) (float64, Gamma) {
	bx, by := b.Re-a.Re, b.Im-a.Im
	ab := bx*bx + by*by
	if ab == 0 {
		return math.Hypot(p.Re-a.Re, p.Im-a.Im), a
	}
	t := ((p.Re-a.Re)*bx + (p.Im-a.Im)*by) / ab
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	q := Gamma{Re: a.Re + t*bx, Im: a.Im + t*by}
	return math.Hypot(p.Re-q.Re, p.Im-q.Im), q
}

// snapCrossings is the nearest crossing of the grid, of whichever nets are drawn,
// and whether any of them stood within the pull. The impedance net is read in the
// pointer's own figures; the second net is painted half a turn round the same
// disk, which is a reflection through its centre and so leaves distances as it
// found them. That net's crossing is therefore looked for as the mirrored place,
// in the mirrored answer, rather than by a second search worked out for curves
// which are the first net's own - and the nearer of the two is what the pointer
// is pulled to, since neither net is the one a person means by pointing.
func (ch *chart) snapCrossings(g Gamma, room float64) (Gamma, bool) {
	if !ch.props.Snap.Grid {
		return Gamma{}, false
	}
	best, bestd, found := ch.snapNet(g, room, false)
	if !ch.props.Grid.Admittance {
		return best, found
	}
	over := Gamma{Re: -g.Re, Im: -g.Im}
	q, d, ok := ch.snapNet(over, room, true)
	if ok && (!found || d < bestd) {
		return Gamma{Re: -q.Re, Im: -q.Im}, true
	}
	return best, found
}

// snapNet is the nearest crossing of one net, told in that net's own figures, as
// far off it the pointer stands and whether the pull reaches that far. Which net
// is the caller's saying: the second one is the first's ladders read as
// conductance and susceptance, which are only the same numbers held the other way
// about, and searching it for the impedance rungs would look for curves that are
// drawn nowhere.
//
// The crossing of the ring named r and the arc named x is the place z = r + jx
// reads as, so its candidates are worked out of the values the chart was drawn
// for rather than out of where two curves meet: the same answer, and no circle
// solved for it. Rings are tried only as far as the pointer stands from each of
// them, since no crossing of a ring can be nearer than the ring itself, and the
// room left over after a closer crossing is found narrows what the next ring has
// to be tried for. Where the axis is drawn it is tried as the reactance of none
// at all, which is what it is and the one line every resistance ring crosses.
func (ch *chart) snapNet(g Gamma, room float64, admittance bool) (Gamma, float64, bool) {
	pal, d := ch.view.pal, ch.view.disk
	var rs, xs []float64
	if admittance {
		rs, xs = ch.admittanceResistance(pal, d), ch.admittanceReactance(pal, d)
	} else {
		rs, xs = ch.resistance(pal, d), ch.reactance(pal, d)
	}
	if ch.props.Labels.Axis {
		// The ladder came out of the density, which hands back a slice each
		// time so that nobody can write through it; it is copied anyway, since
		// what is being added is this search's own business and not the
		// ladder's.
		xs = append(append([]float64{}, xs...), 0)
	}
	var best Gamma
	bestd, found := room, false
	for _, r := range rs {
		c, ok := ResistanceRing(r)
		if !ok {
			continue
		}
		if gap := math.Abs(math.Hypot(g.Re-c.CX, g.Im-c.CY) - c.R); gap > bestd {
			continue
		}
		for _, x := range xs {
			q := FromZ(Z{R: r, X: x})
			if dd := math.Hypot(g.Re-q.Re, g.Im-q.Im); dd <= bestd {
				best, bestd, found = q, dd, true
			}
		}
	}
	return best, bestd, found
}
