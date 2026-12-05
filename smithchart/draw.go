package smithchart

import (
	"github.com/egoist/mygo/ui"
)

// How far the rim's scale is painted past the disk's edge: its marks in
// DIPs, and its numbers in the size they are written at.
const (
	rimTick      = 3
	rimTickMajor = 6
	rimReach     = 1.3
)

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

	ch.paintGrid(p, pal, d)
	ch.paintLabels(p, pal, d)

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

// paintGrid strokes the two families of rings and the axis between them.
// They are one path and one stroke: the grid is a hundred curves, and each
// of them asking for a paint of its own would say the same thing at a cost.
func (ch *chart) paintGrid(p *ui.Painter, pal Palette, d disk) {
	path := &ui.Path{}
	for _, v := range ch.resistance() {
		if c, ok := ResistanceRing(v); ok {
			circle(path, d, c)
		}
	}
	for _, v := range ch.reactance() {
		if a, ok := ReactanceRing(v); ok {
			arc(path, d, a)
		}
	}
	width := max(pal.RingWidth, 0.5)
	p.StrokePath(path, width, pal.Ring)

	// The axis is the reactance of none at all, and the one line every
	// resistance ring crosses.
	axis := &ui.Path{}
	x0, y0 := d.at(Gamma{Re: -1})
	x1, y1 := d.at(Gamma{Re: 1})
	axis.MoveTo(x0, y0).LineTo(x1, y1)
	p.StrokePath(axis.Cap(ui.ButtCap), width, pal.Axis)

	edge := &ui.Path{}
	circle(edge, d, Circle{R: 1})
	p.StrokePath(edge, max(pal.EdgeWidth, 0.5), pal.Edge)
}

// paintLabels writes the figures that name the grid. The resistance rings
// are numbered above the axis, where their own crossing of it is, and the
// reactance arcs at the end away from the open circuit, where the arc itself
// runs out. The rim is numbered outside the edge altogether, which is the
// room the view's margin keeps for it.
func (ch *chart) paintLabels(p *ui.Painter, pal Palette, d disk) {
	if ch.props.Labels.Resistance {
		for _, v := range ch.resistance() {
			t := shapeText(formatValue(v), pal.TextSize)
			x, y := d.at(ResistanceLabel(v))
			t.put(p, x, y-pal.TextSize-3, alignCentre, pal.Text)
		}
	}
	if ch.props.Labels.Reactance {
		for _, v := range ch.reactance() {
			t := shapeText(formatValue(v), pal.SmallSize)
			x, y := d.at(ReactanceLabel(v))
			t.put(p, x, y-t.ascent/2, alignCentre, pal.Text)
		}
	}
	if ch.props.Labels.Rings {
		ticks := &ui.Path{}
		for _, m := range RimTicks(rimStep, rimLabel) {
			reach := float32(rimTick)
			if m.Label != "" {
				reach = float32(rimTickMajor)
			}
			x0, y0 := d.out(m.Angle, d.R)
			x1, y1 := d.out(m.Angle, d.R+reach)
			ticks.MoveTo(x0, y0).LineTo(x1, y1)
		}
		p.StrokePath(ticks.Cap(ui.ButtCap), max(pal.TickWidth, 0.5), pal.Tick)
		for _, m := range RimTicks(rimStep, rimLabel) {
			if m.Label == "" {
				continue
			}
			t := shapeText(m.Label, pal.SmallSize)
			x, y := d.out(m.Angle, d.R+pal.SmallSize*rimReach)
			t.put(p, x, y-t.ascent/2, alignCentre, pal.Small)
		}
	}
}

// paintTrace joins a sweep's measurements with a line, breaking it wherever
// one of them is off the chart: a gap in a sweep says the reading was not a
// place on the chart, which a line drawn through it would hide.
func (ch *chart) paintTrace(p *ui.Painter, d disk, pal Palette, t Trace, i int) {
	path := &ui.Path{}
	open := true
	for _, z := range t.Points {
		g := FromZ(z)
		x, y := d.at(g)
		if !g.Inside() {
			open = true
			continue
		}
		if open {
			path.MoveTo(x, y)
			open = false
			continue
		}
		path.LineTo(x, y)
	}
	c := t.Color
	if c.A == 0 {
		c = pal.TraceColor(i)
	}
	p.StrokePath(path, max(pal.TraceWidth, 0.5), c)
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
		t := shapeText(pt.Name, pal.TextSize)
		// The name is written to the right of its point while there is
		// room, and to the left where the chart runs out.
		off, align := pal.Dot, alignLeft
		if x+t.width+pal.Dot > d.CX+d.R {
			off, align = -pal.Dot, alignRight
		}
		t.put(p, x+off, y-t.ascent/2, align, pal.Text)
	}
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
}

// paintVSWR rings the chart through a point and writes the ratio where its
// ring crosses the axis on the way out to the open circuit, which is the one
// place a printed chart reads it from. A ratio of nothing at all is a matched
// load, which is the centre and rings nothing.
func paintVSWR(p *ui.Painter, d disk, pal Palette, g Gamma, c ui.Color) {
	v := g.VSWR()
	ring, ok := VSWRCircle(v)
	if !ok {
		return
	}
	path := &ui.Path{}
	circle(path, d, ring)
	dash := max(pal.RingWidth, 0.5) * 3
	p.StrokePath(path.Cap(ui.ButtCap).Dash(0, dash, dash), max(pal.RingWidth, 0.5), c)
	t := shapeText(figure(v, 2), pal.SmallSize)
	x, y := d.at(Gamma{Re: ring.R})
	t.put(p, x, y-t.ascent-2, alignCentre, c)
}
