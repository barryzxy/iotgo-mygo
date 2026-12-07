package smithchart

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// The scale round the chart's edge is three columns of figures out of two
// readings of a place. A printed chart lays them one outside the other, from
// the wavelengths nearest its own edge out to the angle of the reflection
// coefficient, and vue-smith-chart carries the same three at 48, 72 and 32
// past its radius. Its figures are turned with the rim, so that each of them
// takes its own height out along the radius rather than its width: the
// graduation then needs a third of the room standing figures ask and the disk
// keeps the rest. The turn keeps every figure readable from outside the chart,
// and the ones under the centre take a half turn back, so that the bottom of
// the rim is not an invitation to tilt the page. A circle outside the furthest
// column closes the graduation into a band, as a printed chart and the bezel of
// an instrument do.

// rimColumn is one of the columns of figures round the edge: the places its
// marks stand, and how far past the edge its own figures are written, in DIPs.
type rimColumn struct {
	marks []RimMark
	at    float32
}

// rimColumns are the columns the caller asked for, nearest first, each written
// far enough out to clear the one before it. The two wavelength columns are
// graduated at the very same places and differ only in the figure written
// there, which is why they can share one set of marks.
func rimColumns(l Labels, pal Palette) []rimColumn {
	var out []rimColumn
	if l.Rings {
		out = append(out, rimColumn{marks: RimTicks(rimStep, rimLabel)})
	}
	if l.RimLoad {
		out = append(out, rimColumn{marks: RimTicksLoad(rimStep, rimLabel)})
	}
	if l.RimDegrees {
		out = append(out, rimColumn{marks: RimDegrees(rimDegreesStep, rimDegreesLabel)})
	}
	// The first column hangs off the edge by a share of the size its figures
	// are written at; the ones outside it are clear of the figures of the one
	// before it, and no nearer than the palette's own least gap.
	at, prevH := pal.RimReach*pal.SmallSize, float32(0)
	for i := range out {
		_, high := rimFigureSize(out[i].marks, pal)
		if i > 0 {
			// A figure is turned with the rim, so it is its height, not its width,
			// that lies along the radius. Two columns half their heights apart
			// clear one another wherever they stand; the width a standing figure
			// would have had to keep between them is only wanted along the arc,
			// where the marks are further apart than any number is wide.
			at += max(pal.RimGap*pal.SmallSize, (high+prevH)/2+1)
		}
		out[i].at, prevH = at, high
	}
	return out
}

// rimBezel is how far past the edge the circle enclosing the graduation is
// drawn: outside the furthest column's figures by half the gap the columns keep
// from one another, so the scale reads as a band of its own rather than as
// numbers loose round the chart. It is called only when there is a column.
func rimBezel(columns []rimColumn, pal Palette) float32 {
	last := columns[len(columns)-1]
	_, high := rimFigureSize(last.marks, pal)
	return last.at + high/2 + pal.RimGap*pal.SmallSize/2
}

// rimFigureSize is the widest of a column's numbers and how tall they stand:
// the two dimensions a column outside it has to get clear of.
func rimFigureSize(marks []RimMark, pal Palette) (wide, high float32) {
	for _, m := range marks {
		if m.Label == "" {
			continue
		}
		t := shapeText(m.Label, pal.SmallSize)
		if t.width > wide {
			wide = t.width
		}
		// Every figure of a column is shaped at the one size, so the height is
		// the same read off any of them.
		high = t.ascent
	}
	return wide, high
}

// rimFigure is one of the rim's numbers as it is laid out: the place round the
// disk it stands at, how far out, how far it reaches along the arc and across
// the radius, the figure itself and the text it was shaped from, and which of
// the columns wrote it.
type rimFigure struct {
	angle  float64
	radius float32
	x, y   float32
	w, h   float32
	label  string
	fig    text
	column int
}

// rimFigures lays the columns' numbers out round a disk. It is kept apart from
// painting them so that a test can say the columns do not write one figure
// over another, and do not reach past the room the chart asked its box for,
// without going through the pixels and the blend of every glyph in them. A
// figure's (w) is its own width, which is the room it takes along the arc once
// turned, and (h) its height, which is the room it takes out along the radius.
func rimFigures(columns []rimColumn, pal Palette, d disk) []rimFigure {
	var out []rimFigure
	for i, col := range columns {
		for _, m := range col.marks {
			if m.Label == "" {
				continue
			}
			t := shapeText(m.Label, pal.SmallSize)
			radius := d.R + col.at
			x, y := d.out(m.Angle, radius)
			out = append(out, rimFigure{
				angle:  m.Angle,
				radius: radius,
				x:      x, y: y,
				w: t.width, h: t.ascent,
				label: m.Label, fig: t, column: i,
			})
		}
	}
	return out
}

// paintRim writes the graduation round the chart's edge and the figures at it:
// the wavelengths toward the generator, those toward the load, and the angle of
// the reflection coefficient, each column written further out than the one
// before it so that all three can be read at once. The marks of the columns
// overlap, being 1.44 degrees and 2 degrees apart, and are painted as one path:
// the band they make is the rim's own, not one scale's or another's.
func (ch *chart) paintRim(p *ui.Painter, pal Palette, d disk) {
	columns := rimColumns(ch.props.Labels, pal)
	marks := &ui.Path{}
	for _, col := range columns {
		for _, m := range col.marks {
			reach := pal.RimTick
			if m.Label != "" {
				reach = pal.RimTickMajor
			}
			x0, y0 := d.out(m.Angle, d.R)
			x1, y1 := d.out(m.Angle, d.R+reach)
			marks.MoveTo(x0, y0).LineTo(x1, y1)
		}
	}
	p.StrokePath(marks.Cap(ui.ButtCap), max(pal.TickWidth, 0.5), pal.Tick)

	// The circle closing the band is painted before the figures, so that one
	// whose arc happens to reach it goes over the line instead of cutting it.
	if len(columns) > 0 {
		bezel := &ui.Path{}
		bezel.Circle(d.CX, d.CY, d.R+rimBezel(columns, pal))
		p.StrokePath(bezel, max(pal.TickWidth, 0.5), pal.Tick)
	}

	for _, f := range rimFigures(columns, pal, d) {
		// Turned with the rim, as a printed chart carries its scale: the figure
		// reads along the tangent, with its top facing out of the disk, and takes
		// a half turn back under the centre rather than read upside down.
		p.Transform(ui.Rotation(rimTurn(f.angle, d.rot)).Around(f.x, f.y), func() {
			f.fig.put(p, f.x, f.y-f.h/2, alignCentre, pal.Small)
		})
	}
}

// rimTurn is the degrees a figure standing at that angle round the disk is
// turned by. The angle is the chart's own, so a turned disk carries its
// graduation round the turn as well.
func rimTurn(angle, rot float64) float32 {
	phi := angle - rot
	// Turned so that the figure's top lies out along the radius, which is the
	// way the scale is read from outside the chart.
	deg := float32(90 - phi*180/math.Pi)
	if math.Sin(phi) < 0 {
		// Under the centre the same turn would lay the figure upside down; half a
		// turn back reads it from inside instead, which costs the reader nothing.
		deg += 180
	}
	return deg
}
