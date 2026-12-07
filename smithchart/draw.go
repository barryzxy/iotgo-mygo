package smithchart

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// slot is one of the chart's numbers as it is laid out: the place its centre
// stands at, the top it is written from and the figure itself. Kept apart from
// painting it so that a crowded ladder can be asked whether it writes one
// figure over another, and the answer had without reading the pixels of every
// glyph in the box.
type slot struct {
	x, y float32
	fig  text
}

// box is what a figure covers, written centred on its place and standing from
// its top by its own height.
func (s slot) box() (x0, y0, x1, y1 float32) {
	return s.x - s.fig.width/2, s.y, s.x + s.fig.width/2, s.y + s.fig.ascent
}

// covers says whether the figure falls within the box it is given.
func (s slot) covers(x0, y0, x1, y1 float32) bool {
	a, b, c, d := s.box()
	return a < x1 && x0 < c && b < y1 && y0 < d
}

// hasRoom says whether a figure still has the gap it wants to every one laid
// before it. Two numbers painted over one another read as a third, wrong one,
// so a crowded ladder gives way to what was written first instead of filling
// the band with ink.
func hasRoom(laid []slot, s slot, gap float32) bool {
	x0, y0, x1, y1 := s.box()
	for _, o := range laid {
		if o.covers(x0-gap, y0-gap, x1+gap, y1+gap) {
			return false
		}
	}
	return true
}

// figureGap is the least room left between two of the chart's numbers, told in
// the size the smaller of them is written at. Half a figure of room, rather
// than a hair, is what keeps a crowded row of them from reading as one word.
func figureGap(pal Palette) float32 { return pal.SmallSize / 2 }

// paint draws one frame of the chart: the disk and the net of rings on it,
// the figures that name them, what the caller measured on top, and what the
// pointer is asking for.
func (ch *chart) paint(p *ui.Painter, pal Palette, d disk, r ui.Rect) {
	if d.R <= 0 {
		return
	}
	face := &ui.Path{}
	circle(face, d, Circle{R: 1})
	p.FillPath(face, pal.Disk)

	ch.paintFine(p, pal, d)
	ch.paintGrid(p, pal, d)
	if ch.props.Labels.StandingWave {
		ch.paintWave(p, pal, d)
	}
	// The reading's own figures are booked first: a measurement is what a
	// person came to the chart for, and a ring's number that would land on its
	// ratio or its name is the one that gives way.
	laid := ch.bookReading(pal, d)
	ch.paintLabels(p, pal, d, &laid)

	// A sweep that runs off the chart, as one taken through a negative
	// resistance does, stops at the edge rather than painting over the
	// figures round it. A point is left out of the clip altogether: it is
	// one measurement, and its dot is read whole or not at all.
	p.ClipPath(face, func() {
		for i, t := range ch.props.Traces {
			ch.paintTrace(p, d, pal, t, i)
		}
	})
	ch.paintPoints(p, pal, d)
	ch.paintReadout(p, pal, d, r)
}

// strokePath strokes one path at a role's width, in its colour, in its line
// style. Every line the chart draws that can be styled goes through here, so that
// a style added to the palette cannot be missed by the very curve it was added
// for, and so the floor under a width is said once: a chart asked for no stroke
// at all is a chart whose lines have gone missing.
func strokePath(p *ui.Painter, path *ui.Path, w float32, c s.Color, s Style) {
	w = max(w, 0.5)
	s.apply(path, w)
	p.StrokePath(path, w, c)
}

// paintGrid strokes the nets the chart was asked for, the lines they are read
// against and the edge the whole of it stops at. Each net is one path and one
// stroke: a grid is a hundred curves, and each of them asking for a paint of
// its own would say the same thing at a cost.
func (ch *chart) paintGrid(p *ui.Painter, pal Palette, d disk) {
	ch.paintNet(p, pal, d, ch.resistance(pal, d), ch.reactance(pal, d),
		pal.Ring, pal.RingWidth, StyleSolid)
	if ch.props.Grid.Admittance {
		// The second net is the first held the other way, which is a half turn
		// of the same disk rather than a second set of curves to work out: a
		// conductance is a resistance read from the short circuit end.
		ch.paintNet(p, pal, ch.admittanceDisk(d), ch.admittanceResistance(pal, d),
			ch.admittanceReactance(pal, d), pal.Admittance, pal.AdmittanceWidth, pal.AdmittanceStyle)
	}
	if ch.props.Labels.Quality {
		ch.paintQuality(p, pal, d)
	}

	// The axis is the reactance of none at all, and the one line every
	// resistance ring crosses.
	if ch.props.Labels.Axis {
		axis := &ui.Path{}
		x0, y0 := d.at(Gamma{Re: -1})
		x1, y1 := d.at(Gamma{Re: 1})
		axis.MoveTo(x0, y0).LineTo(x1, y1)
		strokePath(p, axis.Cap(ui.ButtCap), pal.RingWidth, pal.Axis, StyleSolid)
	}
	// The other coordinate line is square across it, and is where a reading's
	// phase is a quarter of a turn off the axis rather than on it.
	if ch.props.Labels.Coordinates {
		cross := &ui.Path{}
		x0, y0 := d.at(Gamma{Im: -1})
		x1, y1 := d.at(Gamma{Im: 1})
		cross.MoveTo(x0, y0).LineTo(x1, y1)
		strokePath(p, cross.Cap(ui.ButtCap), pal.RingWidth, pal.Axis, StyleSolid)
	}

	edge := &ui.Path{}
	circle(edge, d, Circle{R: 1})
	p.StrokePath(edge, max(pal.EdgeWidth, 0.5), pal.Edge)
}

// paintNet strokes one family of resistance rings and one of reactance arcs, in
// the colour it was given, at the width and in the line style it was given, on the
// disk it was given: the impedance net and the admittance net are the same two
// curves painted apart by half a turn, and a chart that lays one of them finer
// than the other says which reading the disk was taken on.
func (ch *chart) paintNet(p *ui.Painter, pal Palette, d disk, rs, xs []float64, c s.Color, w float32, s Style) {
	path := &ui.Path{}
	for _, v := range rs {
		if ring, ok := ResistanceRing(v); ok {
			circle(path, d, ring)
		}
	}
	for _, v := range xs {
		if a, ok := ReactanceRing(v); ok {
			arc(path, d, a)
		}
	}
	strokePath(p, path, w, c, s)
}

// paintQuality strokes the arcs of equal Q, each with its own mirror under the
// axis: the inductive half and the capacitive half of the same quality, which
// are one circle's two ends rather than two circles.
func (ch *chart) paintQuality(p *ui.Painter, pal Palette, d disk) {
	path := &ui.Path{}
	for _, q := range DefaultQ() {
		a, ok := QCircle(q)
		if !ok {
			continue
		}
		arc(path, d, a)
		arc(path, d, Arc{CX: a.CX, CY: -a.CY, R: a.R, From: -a.To, To: -a.From})
	}
	strokePath(p, path, pal.RingWidth, pal.Quality, pal.QualityStyle)
}

// admittanceDisk is the disk the second net is painted on: this one held half
// a turn further round than the chart is being read at, so that a chart turned
// to be read as admittance keeps its two nets a half turn apart rather than
// laying them on each other.
func (ch *chart) admittanceDisk(d disk) disk { return d.turned(d.rot + math.Pi) }

// paintLabels writes the figures that name the grid. The resistance rings
// are numbered above the axis, where their own crossing of it is, and the
// reactance arcs at the end away from the open circuit, where the arc itself
// runs out. The rim is numbered outside the edge altogether, which is the
// room the view's margin keeps for it. Every one of them is laid against the
// room the reading already took and the figures laid before it, since a fine
// ladder numbers far more rings than the axis has room for.
func (ch *chart) paintLabels(p *ui.Painter, pal Palette, d disk, laid *[]slot) {
	ch.paintNetLabels(p, pal, d, laid, ch.resistance(pal, d), ch.reactance(pal, d),
		ch.props.Labels.Resistance, ch.props.Labels.Reactance, pal.Text)
	if ch.props.Grid.Admittance && (ch.props.Labels.Conductance || ch.props.Labels.Susceptance) {
		// The second net's figures are in its own colour, because the two nets
		// cross one another and a number read off the wrong one is a wrong
		// number said confidently.
		ch.paintNetLabels(p, pal, ch.admittanceDisk(d), laid, ch.admittanceResistance(pal, d),
			ch.admittanceReactance(pal, d), ch.props.Labels.Conductance,
			ch.props.Labels.Susceptance, pal.Admittance)
	}
	if ch.props.Labels.Quality {
		ch.paintQualityLabels(p, pal, d, laid)
	}
	if ch.props.Labels.anyRim() {
		ch.paintRim(p, pal, d)
	}
}

// bookReading is the room the reading's figures take along the axis: the
// standing-wave ratio at its own ring for every point that carries one and for
// what the pointer is asking for, and the name the caller gave a point.
func (ch *chart) bookReading(pal Palette, d disk) []slot {
	var laid []slot
	gap := figureGap(pal)
	book := func(s slot) {
		if hasRoom(laid, s, gap) {
			laid = append(laid, s)
		}
	}
	for _, pt := range ch.props.Points {
		g := FromZ(pt.Z)
		if !g.Inside() {
			continue
		}
		if pt.Name != "" {
			book(nameSlot(d, pal, g, pt.Name))
		}
		if pt.VSWR {
			if ring, ok := VSWRCircle(g.VSWR()); ok {
				book(vswrSlot(d, pal, g.VSWR(), ring.R))
			}
		}
	}
	if ch.view.Shown {
		if ring, ok := VSWRCircle(ch.view.gamma.VSWR()); ok {
			book(vswrSlot(d, pal, ch.view.gamma.VSWR(), ring.R))
		}
	}
	return laid
}

// paintNetLabels numbers one net from the places netSlots laid it out, giving
// way to whatever is written already: a figure that has no room left is left
// out, and the ladder it belongs to is still drawn, since a curve nobody named
// can be read off its neighbours while two figures on one place can be read as
// neither.
func (ch *chart) paintNetLabels(p *ui.Painter, pal Palette, d disk, laid *[]slot,
	rs, xs []float64, numberRings, numberArcs bool, c s.Color) {
	gap := figureGap(pal)
	for _, s := range netSlots(d, pal, rs, xs, numberRings, numberArcs) {
		if !hasRoom(*laid, s, gap) {
			continue
		}
		*laid = append(*laid, s)
		s.fig.put(p, s.x, s.y, alignCentre, c)
	}
}

// netSlots lays one net's figures out: the rings where they cross the axis on
// the way out to the short circuit, the arcs at the end of their own curve.
// Kept apart from painting them so that a crowded ladder can be asked which of
// its numbers have room and which do not, without going through the pixels of
// every glyph in the box.
func netSlots(d disk, pal Palette, rs, xs []float64, numberRings, numberArcs bool) []slot {
	var out []slot
	if numberRings {
		for _, v := range rs {
			t := shapeText(formatValue(v), pal.TextSize)
			x, y := d.at(ResistanceLabel(v))
			out = append(out, slot{x: x, y: y - pal.TextSize - 3, fig: t})
		}
	}
	if numberArcs {
		for _, v := range xs {
			t := shapeText(formatValue(v), pal.SmallSize)
			x, y := d.at(ReactanceLabel(v))
			out = append(out, slot{x: x, y: y - t.ascent/2, fig: t})
		}
	}
	return out
}

// paintQualityLabels writes each quality at the top of its own arc, which is
// the one place on it a figure is clear of the arc it belongs to and of the
// axis every other figure of the chart is read against.
func (ch *chart) paintQualityLabels(p *ui.Painter, pal Palette, d disk, laid *[]slot) {
	gap := figureGap(pal)
	for _, q := range DefaultQ() {
		t := shapeText(formatValue(q), pal.SmallSize)
		x, y := d.at(QLabel(q))
		// Written right-aligned at x+t.width, which is the same place as
		// centred half a figure further out.
		s := slot{x: x + t.width/2, y: y - t.ascent/2, fig: t}
		if !hasRoom(*laid, s, gap) {
			continue
		}
		*laid = append(*laid, s)
		s.fig.put(p, s.x, s.y, alignCentre, pal.Quality)
	}
}

// paintTrace joins a sweep's measurements with a line, breaking it wherever
// one of them is off the chart: a gap in a sweep says the reading was not a
// place on the chart, which a line drawn through it would hide.
func (ch *chart) paintTrace(p *ui.Painter, d disk, pal Palette, t Trace, i int) {
	pts := traceScreenPoints(d, t.Points)
	if len(pts) < 2 {
		return
	}
	useGradient := t.FreqGradient && len(t.FreqHz) == len(t.Points)
	fmin, fmax := freqSpan(t.FreqHz)
	base := t.Color
	if base.A == 0 {
		base = pal.TraceColor(i)
	}
	w := max(pal.TraceWidth, 0.5)
	if !useGradient {
		path := &ui.Path{}
		for j, sp := range pts {
			if j == 0 {
				path.MoveTo(sp.x, sp.y)
				continue
			}
			path.LineTo(sp.x, sp.y)
		}
		strokePath(p, path, w, base, t.Style)
		ch.paintTraceArrows(p, pts, base, w, t)
		return
	}
	end := pal.Mark
	if end.A == 0 {
		end = pal.Readout
	}
	for j := 1; j < len(pts); j++ {
		tint := traceTintAt(t.FreqHz, pts[j].idx, fmin, fmax)
		c := base.Mix(end, tint)
		seg := &ui.Path{}
		seg.MoveTo(pts[j-1].x, pts[j-1].y).LineTo(pts[j].x, pts[j].y)
		strokePath(p, seg, w, c, t.Style)
	}
	ch.paintTraceArrows(p, pts, base, w, t)
}

type screenPt struct {
	x, y float32
	idx  int
}

func traceScreenPoints(d disk, zs []Z) []screenPt {
	var out []screenPt
	open := true
	for idx, z := range zs {
		g := FromZ(z)
		if !g.Inside() {
			open = true
			continue
		}
		x, y := d.at(g)
		if open {
			out = append(out, screenPt{x: x, y: y, idx: idx})
			open = false
			continue
		}
		out = append(out, screenPt{x: x, y: y, idx: idx})
	}
	return out
}

func freqSpan(freq []float64) (min, max float64) {
	if len(freq) == 0 {
		return 0, 1
	}
	min, max = freq[0], freq[0]
	for _, f := range freq[1:] {
		if f < min {
			min = f
		}
		if f > max {
			max = f
		}
	}
	if max <= min {
		max = min + 1
	}
	return min, max
}

func traceTintAt(freq []float64, idx int, fmin, fmax float64) float32 {
	if idx < 0 || idx >= len(freq) {
		return 0
	}
	t := (freq[idx] - fmin) / (fmax - fmin)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return float32(t)
}

func (ch *chart) paintTraceArrows(p *ui.Painter, pts []screenPt, c s.Color, w float32, t Trace) {
	if !t.Arrows || len(pts) < 2 {
		return
	}
	every := t.ArrowEvery
	if every <= 0 {
		every = max(1, len(pts)/8)
	}
	size := w * 2.5
	for j := every; j < len(pts); j += every {
		fillArrowhead(p, pts[j-1].x, pts[j-1].y, pts[j].x, pts[j].y, size, c)
	}
	// The stride rarely lands on the sweep's last reading, and the direction is
	// worth most exactly there - it is where the sweep ended up. Skipped when the
	// stride already marked that segment, so the same chevron is not laid twice.
	if n := len(pts); (n-1)%every != 0 {
		fillArrowhead(p, pts[n-2].x, pts[n-2].y, pts[n-1].x, pts[n-1].y, size, c)
	}
}

func fillArrowhead(p *ui.Painter, x0, y0, x1, y1, size float32, c s.Color) {
	angle := math.Atan2(float64(y1-y0), float64(x1-x0))
	ca, sa := float32(math.Cos(angle)), float32(math.Sin(angle))
	tipX, tipY := x1, y1
	backX := tipX - ca*size
	backY := tipY - sa*size
	leftX := backX - sa*size*0.55
	leftY := backY + ca*size*0.55
	rightX := backX + sa*size*0.55
	rightY := backY - ca*size*0.55
	path := &ui.Path{}
	path.MoveTo(tipX, tipY).LineTo(leftX, leftY).LineTo(rightX, rightY).Close()
	p.FillPath(path, c)
}

// paintPoints holds up the measurements that are one reading each, with the
// ring of the standing-wave ratio through them where the caller asks for it,
// and the name the caller gave them beside them.
func (ch *chart) paintPoints(p *ui.Painter, pal Palette, d disk) {
	for _, pt := range ch.props.Points {
		g := FromZ(pt.Z)
		if !g.Inside() {
			continue
		}
		c := pt.Color
		if c.A == 0 {
			c = pal.Mark
		}
		if pt.VSWR {
			paintVSWR(p, d, pal, g, c)
		}
		x, y := d.at(g)
		dot := &ui.Path{}
		dot.Circle(x, y, max(pal.Dot, 1)/2)
		p.FillPath(dot, c)
		if pt.Name == "" {
			continue
		}
		// The name is written where it was booked, so that the grid's own
		// figures gave way to it rather than painting half a glyph into it.
		s := nameSlot(d, pal, g, pt.Name)
		s.fig.put(p, s.x, s.y, alignCentre, pal.Text)
	}
}

// nameSlot is where a point's name is written: to the right of its mark while
// there is room, and to the left where the chart runs out. Kept apart from
// painting it so that booking the room and writing the figure cannot drift to
// two different places.
func nameSlot(d disk, pal Palette, g Gamma, name string) slot {
	t := shapeText(name, pal.TextSize)
	x, y := d.at(g)
	off := pal.Dot
	if x+t.width+pal.Dot > d.CX+d.R {
		off = -pal.Dot - t.width
	}
	return slot{x: x + off + t.width/2, y: y - t.ascent/2, fig: t}
}

// vswrSlot is where a standing-wave ratio is written: on the axis at its own
// ring's crossing on the way out to the open circuit, which is the one place a
// printed chart reads it from.
func vswrSlot(d disk, pal Palette, v, reach float64) slot {
	t := shapeText(figure(v, 2), pal.SmallSize)
	x, y := d.at(Gamma{Re: reach})
	return slot{x: x, y: y - t.ascent - 2, fig: t}
}

// paintReadout is what the pointer or the keys are asking for: the line from
// the matched centre out to it, the ring of its ratio through it, and the
// figures, in the corner of the box, where there is always room for them and
// a reading that followed the pointer would be written over the very grid it
// is read from.
func (ch *chart) paintReadout(p *ui.Painter, pal Palette, d disk, r ui.Rect) {
	v := ch.view
	if !v.Shown {
		return
	}
	// The place itself, not the impedance it stands for: at the open circuit
	// there are no figures to read back from, and the reading would go.
	g := v.gamma
	x, y := d.at(g)
	paintVSWR(p, d, pal, g, pal.VSWR)

	line := &ui.Path{}
	line.MoveTo(d.CX, d.CY).LineTo(x, y)
	p.StrokePath(line.Cap(ui.ButtCap), max(pal.RingWidth, 0.5), pal.VSWR)

	mark := &ui.Path{}
	mark.Circle(x, y, max(pal.Dot, 1))
	p.StrokePath(mark.Cap(ui.RoundCap), max(pal.MarkWidth, 0.5), pal.Readout)

	z := shapeText(FormatZ(v.Picked), pal.TextSize)
	phase := shapeText(FormatGamma(g), pal.SmallSize)
	pad := pal.TextSize * 0.6
	z.put(p, r.X+pad, r.Y+pad, alignLeft, pal.Readout)
	phase.put(p, r.X+pad, r.Y+pad+z.ascent+2, alignLeft, pal.Text)
	if z0 := ch.props.ReferenceZ0; z0 > 0 {
		ref := shapeText(FormatReferenceZ0(z0), pal.SmallSize)
		ref.put(p, r.X+pad, r.Y+pad+z.ascent+phase.ascent+4, alignLeft, pal.Small)
	}
}

// paintVSWR rings the chart through a point and writes the ratio where its
// ring crosses the axis on the way out to the open circuit, which is the one
// place a printed chart reads it from. A ratio of nothing at all is a matched
// load, which is the centre and rings nothing.
func paintVSWR(p *ui.Painter, d disk, pal Palette, g Gamma, c s.Color) {
	v := g.VSWR()
	ring, ok := VSWRCircle(v)
	if !ok {
		return
	}
	path := &ui.Path{}
	circle(path, d, ring)
	strokePath(p, path, pal.RingWidth, c, pal.VSWRStyle)
	s := vswrSlot(d, pal, v, ring.R)
	s.fig.put(p, s.x, s.y, alignCentre, c)
}
