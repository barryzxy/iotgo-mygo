package smithchart

import (
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// arcLabel is how far out, as a share of the disk's radius, a reactance arc
// is numbered: just inside the edge its own curve runs to, so that the
// figure sits on the arc it names rather than outside the chart.
const arcLabel = 0.94

// disk is where the chart's own plane is painted: the centre of its unit
// circle and the radius that circle is drawn with, in DIPs. The chart's y
// grows upward, as a printed chart's does, and a window's grows downward,
// which is the one thing this mapping turns over.
type disk struct {
	CX, CY, R float32
	// rot turns the whole chart about its centre, in radians, clockwise as
	// it is looked at. Nothing about a measurement changes: it is the same
	// plane, held the other way, which is what an admittance chart is.
	rot float64
}

// turned is this disk held at that angle. The places it maps are kept as the
// chart's own, so a view remembers a reading the same way whether or not the
// chart it was read from was turned.
func (d disk) turned(rot float64) disk {
	d.rot = rot
	return d
}

// zoomed is this disk given that share of the room it was measured in. Only
// its radius changes: the centre stays where the box puts it, so a zoomed
// chart grows out of the middle of its own box and the pointer, which is read
// against the same disk, picks up the place the chart paints at whatever size
// it was asked for.
func (d disk) zoomed(k float32) disk {
	if k > 0 && k != 1 {
		d.R *= k
	}
	return d
}

// diskFor is the largest disk that fits the box once each side has given up
// margin to the numbers written outside its edge. A box with no room in it
// holds a disk of no radius at all, which paints nothing and reads nothing.
func diskFor(r ui.Rect, margin float32) disk {
	side := min(r.W, r.H) / 2
	if side-margin > 0 {
		side -= margin
	}
	if side <= 0 {
		return disk{}
	}
	return disk{CX: r.X + r.W/2, CY: r.Y + r.H/2, R: side}
}

// offset is the disk as painted where the box it was measured in stands.
func (d disk) offset(dx, dy float32) disk {
	return disk{CX: d.CX + dx, CY: d.CY + dy, R: d.R, rot: d.rot}
}

// spin is a place on the chart's plane after the disk has been turned. It is
// an ordinary turn of the plane, so it is its own inverse at the opposite
// angle - which is the one thing a turned chart has to keep straight: at and
// gammaAt are the same mapping read each way, and a turn said to one and not
// the other makes the pointer pick up a place the chart does not paint.
func spin(re, im, rot float64) (float64, float64) {
	if rot == 0 {
		return re, im
	}
	c, s := math.Cos(rot), math.Sin(rot)
	return re*c - im*s, re*s + im*c
}

// at is where a place on the chart's plane is painted.
func (d disk) at(g Gamma) (x, y float32) {
	re, im := spin(g.Re, g.Im, -d.rot)
	return d.CX + d.R*float32(re), d.CY - d.R*float32(im)
}

// out is the point at that angle round the centre and that far off it, in
// DIPs rather than in the disk's own units, for what is painted outside the
// edge the disk stops at. The angle is the chart's own, so a turned disk
// graduates its rim round the turn as well.
func (d disk) out(angle float64, at float32) (x, y float32) {
	angle -= d.rot
	return d.CX + at*float32(math.Cos(angle)), d.CY - at*float32(math.Sin(angle))
}

// gammaAt is what place of the chart a painted point is on: the same mapping
// read backwards, and the one the pointer is measured with.
func (d disk) gammaAt(x, y float32) Gamma {
	if d.R <= 0 {
		return Gamma{}
	}
	re, im := spin(float64((x-d.CX)/d.R), float64((d.CY-y)/d.R), d.rot)
	return Gamma{Re: re, Im: im}
}

// circle adds a whole ring to path, as the ring's own circle is drawn: the
// disk's radius carries its units out, and the curve closes on itself.
func circle(path *ui.Path, d disk, c Circle) {
	cx, cy := d.at(Gamma{Re: c.CX, Im: c.CY})
	path.Circle(cx, cy, d.R*float32(c.R))
}

// arc adds the piece of a circle an arc is drawn as, open at both ends: they
// land on the disk's edge, where its own stroke takes care of the seam.
func arc(path *ui.Path, d disk, a Arc) {
	x, y := d.at(a.At(0))
	path.MoveTo(x, y)
	forSeg(a.CX, a.CY, a.R, a.From, a.Sweep(), func(p0, c1, c2, p3 Gamma) {
		c1x, c1y := d.at(c1)
		c2x, c2y := d.at(c2)
		e0x, e0y := d.at(p3)
		path.CubeTo(c1x, c1y, c2x, c2y, e0x, e0y)
	})
}

// forSeg cuts an arc into up to four cubic curves and hands each one's two
// ends and two control points, in the chart's own plane, to fn. A ui.Path
// holds no arc command, and a quarter of a turn is as much of one as a cubic
// curve traces to within a thousandth of its radius.
//
// A control point is pushed along the circle's own tangent at the end it
// hangs from, and the push goes the other way when the arc is run backwards,
// which is why the factor carries the sweep's sign rather than its size.
func forSeg(cx, cy, r, from, sweep float64, fn func(p0, c1, c2, p3 Gamma)) {
	const quarter = math.Pi / 2
	n := int(math.Ceil(math.Abs(sweep) / quarter))
	if n < 1 {
		n = 1
	}
	step := sweep / float64(n)
	k := 4 * math.Tan(step/4) / 3 * r
	for i := 0; i < n; i++ {
		a0 := from + float64(i)*step
		a1 := a0 + step
		p0 := point(cx, cy, r, a0)
		p3 := point(cx, cy, r, a1)
		fn(
			p0,
			Gamma{Re: p0.Re - k*math.Sin(a0), Im: p0.Im + k*math.Cos(a0)},
			Gamma{Re: p3.Re + k*math.Sin(a1), Im: p3.Im - k*math.Cos(a1)},
			p3,
		)
	}
}

// point is the place on a circle at that angle.
func point(cx, cy, r, angle float64) Gamma {
	return Gamma{Re: cx + r*math.Cos(angle), Im: cy + r*math.Sin(angle)}
}

// A figure is shaped once and kept: a Draw runs again for every frame, and
// the same handful of numbers naming the same rings comes back for all of
// them, so long as the sizes they are drawn at do not change.
var shaped sync.Map // by the text and the size it is shaped at

// align is which edge of a figure a place is meant for.
const (
	alignLeft = iota
	alignCentre
	alignRight
)

// text is a shaped figure, with the width it covers and the height it
// reaches above the baseline - what it takes to put it anywhere from there.
type text struct {
	glyphs []ui.Glyph
	width  float32
	ascent float32
}

// shapeText shapes a figure, or finds the one shaped before.
func shapeText(s string, size float32) text {
	key := struct {
		s    string
		size float32
	}{s, size}
	if got, ok := shaped.Load(key); ok {
		return got.(text)
	}
	f := ui.Font{Size: size}
	g := ui.Shape(s, f)
	t := text{ascent: f.Metrics().Ascent}
	if len(g) > 0 {
		off := g[0].X
		for i := range g {
			g[i].X -= off
		}
		last := g[len(g)-1]
		t.glyphs, t.width = g, last.X+last.Advance
	}
	shaped.Store(key, t)
	return t
}

// put paints the text with its left, centre or right edge on x and its top on
// y.
func (t text) put(p *ui.Painter, x, y float32, align int, c s.Color) {
	if len(t.glyphs) == 0 {
		return
	}
	switch align {
	case alignCentre:
		x -= t.width / 2
	case alignRight:
		x -= t.width
	}
	p.Glyphs(t.glyphs, x, y+t.ascent, c)
}
