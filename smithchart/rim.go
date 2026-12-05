package smithchart

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// The scale round the chart's edge is three columns of figures out of two
// readings of a place. A printed chart lays them one outside the other, from
// the wavelengths nearest its own edge out to the angle of the reflection
// coefficient, and vue-smith-chart carries the same three at 48, 72 and 32
// past its radius. Those are the distances its figures are laid out at turned
// with the rim, so that they take their height along the radius; these are
// written upright, which is a better thing to read and a wider one to place, so
// how far out each column goes is measured from the figures themselves.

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
	at, prevW, prevH := pal.RimReach*pal.SmallSize, float32(0), float32(0)
	for i := range out {
		wide, high := rimFigureSize(out[i].marks, pal)
		if i > 0 {
			// A figure is written upright, so it is its width that lies along the
			// radius, and the columns pass the short circuit all along one line.
			// Two of them a distance apart along a radius are painted over one
			// another wherever the radius is round enough from the horizontal to
			// fail to clear them by their heights as well, which is at the angle
			// where the two ways fail together: the diagonal of their half-extents.
			need := float32(math.Hypot(float64((wide+prevW)/2), float64((high+prevH)/2))) + 1
			at += max(pal.RimGap*pal.SmallSize, need)
		}
		out[i].at, prevW, prevH = at, wide, high
	}
	return out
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

// widestFigure is the widest of a column's numbers.
func widestFigure(marks []RimMark, pal Palette) float32 {
	wide, _ := rimFigureSize(marks, pal)
	return wide
}

// rimFigure is one of the rim's numbers as it is laid out: the box it covers,
// where its centre stands, the figure itself and the text it was shaped from,
// and which of the columns wrote it.
type rimFigure struct {
	x, y, w, h float32
	label      string
	fig        text
	column     int
}

// rimFigures lays the columns' numbers out round a disk. It is kept apart from
// painting them so that a test can say the columns do not write one figure
// over another, and do not reach past the room the chart asked its box for,
// without going through the pixels and the blend of every glyph in them.
func rimFigures(columns []rimColumn, pal Palette, d disk) []rimFigure {
	var out []rimFigure
	for i, col := range columns {
		for _, m := range col.marks {
			if m.Label == "" {
				continue
			}
			t := shapeText(m.Label, pal.SmallSize)
			x, y := d.out(m.Angle, d.R+col.at)
			out = append(out, rimFigure{x: x, y: y, w: t.width, h: t.ascent, label: m.Label, fig: t, column: i})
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

	for _, f := range rimFigures(columns, pal, d) {
		// A figure is written standing where its own mark is, at the height it
		// is written at: turned with the chart but not turned about, so that
		// the column at the top is read from the top and the one at the bottom
		// is not an invitation to tilt the page.
		f.fig.put(p, f.x, f.y-f.h/2, alignCentre, pal.Small)
	}
}
