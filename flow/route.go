package flow

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// epsilon is how close two points of a route may be before the second is
// taken for the first: a leg that short draws nothing but muddies the
// corners either side of it.
const epsilon = 0.01

// resolvePort is where a port is, and the
// way a lead leaves it. A place on
// the canvas has no way of its own, and
// a node that is not on the screen
// gives nothing at all.
func resolvePort(d *Doc, p Port) (Point, Side, bool) {
	if p.At != nil {
		return *p.At, SideCenter, true
	}
	n := d.NodeByID(p.Node)
	if n == nil {
		return Point{}, p.Side, false
	}
	return anchorPoint(n.Box, p.Side), p.Side, true
}

// route is the polyline a link runs along, in the screen's units: the
// places it is given, a run that leaves each port square to its side and
// turns on the axes when the link asks for that route, and otherwise the
// straight line between the two ports.
func route(d *Doc, l Link, stub float32) []Point {
	from, fromSide, ok := resolvePort(d, l.From)
	if !ok {
		return nil
	}
	to, toSide, ok := resolvePort(d, l.To)
	if !ok {
		return nil
	}
	if len(l.Via) > 0 {
		pts := make([]Point, 0, len(l.Via)+2)
		pts = append(pts, from)
		pts = append(pts, l.Via...)
		return clean(append(pts, to))
	}
	if l.Route != RouteOrthogonal || orthogonalAt(from, to) {
		return clean([]Point{from, to})
	}
	return clean(orthogonal(from, fromSide, to, toSide, stub))
}

// orthogonalAt reports whether two ports already line up on an axis, in
// which case an orthogonal run is the straight one and gains nothing from
// its stubs.
func orthogonalAt(from, to Point) bool {
	return math.Abs(float64(from.X-to.X)) < epsilon || math.Abs(float64(from.Y-to.Y)) < epsilon
}

// orthogonal runs from a port to the other: out of each side, along the
// axes between them, and back into the second. The two stubs it adds at
// each end are what a pipe needs before it can turn.
func orthogonal(from Point, fromSide Side, to Point, toSide Side, stub float32) []Point {
	a, fromH := depart(from, fromSide, to, stub)
	b, toH := depart(to, toSide, from, stub)
	pts := []Point{from, a, b, to}
	switch {
	case fromH && toH:
		// Side to side: across the middle of the run.
		mid := (a.X + b.X) / 2
		pts = []Point{from, a, {mid, a.Y}, {mid, b.Y}, b, to}
	case !fromH && !toH:
		// Top or bottom to top or bottom: across the middle height.
		mid := (a.Y + b.Y) / 2
		pts = []Point{from, a, {a.X, mid}, {b.X, mid}, b, to}
	case fromH:
		// Out sideways, then up or down into the other's mouth.
		pts = []Point{from, a, {b.X, a.Y}, b, to}
	default:
		pts = []Point{from, a, {a.X, b.Y}, b, to}
	}
	return pts
}

// depart is where a lead first goes from
// a port and the axis it runs on:
// square out of a side, and along the axis its other end is farther off
// for a port with no side of its own.
func depart(p Point, side Side, other Point, stub float32) (Point, bool) {
	if side == SideCenter {
		d := lead(p, other, stub)
		return d, d.X != p.X
	}
	o := outward(side)
	return Point{p.X + o.X*stub, p.Y + o.Y*stub}, o.X != 0
}

// lead is where a port with no side
// of its own goes first: straight at the
// other, along the axis they differ on most.
func lead(from, to Point, stub float32) Point {
	if math.Abs(float64(to.X-from.X)) >= math.Abs(float64(to.Y-from.Y)) {
		return Point{from.X + float32(math.Copysign(float64(stub), float64(to.X-from.X))), from.Y}
	}
	return Point{from.X, from.Y + float32(math.Copysign(float64(stub), float64(to.Y-from.Y)))}
}

func l1(a, b Point) float32 {
	return float32(math.Abs(float64(a.X-b.X)) + math.Abs(float64(a.Y-b.Y)))
}

// clean drops the points that sit on their neighbour and the ones that lie
// on the line between their neighbours, so a route whose ports line up
// keeps four corners rather than six it never turns.
func clean(pts []Point) []Point {
	out := make([]Point, 0, len(pts))
	same := func(a, b Point) bool { return l1(a, b) < epsilon }
	for _, p := range pts {
		if len(out) > 0 && same(out[len(out)-1], p) {
			continue
		}
		out = append(out, p)
	}
	changed := true
	for changed {
		changed = false
		kept := make([]Point, 0, len(out))
		for i, p := range out {
			if i > 0 && i < len(out)-1 && straight(out[i-1], p, out[i+1]) {
				changed = true
				continue
			}
			kept = append(kept, p)
		}
		out = kept
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// straight reports whether b lies on the segment from a to c, within the
// rounding a screen's author writes its ports with.
func straight(a, b, c Point) bool {
	if a == c {
		return true
	}
	return math.Abs(float64((c.X-a.X)*(b.Y-a.Y)-(c.Y-a.Y)*(b.X-a.X))) < epsilon*float64(l1(a, c)) &&
		b.X >= min(a.X, c.X)-epsilon && b.X <= max(a.X, c.X)+epsilon &&
		b.Y >= min(a.Y, c.Y)-epsilon && b.Y <= max(a.Y, c.Y)+epsilon
}

// routePath traces a polyline into a path: its points in the screen's
// units, mapped onto r at zoom, its corners rounded by radius, which
// gives way to a leg too short to carry it.
func routePath(pts []Point, r ui.Rect, zoom, radius float32) *ui.Path {
	path := &ui.Path{}
	if len(pts) == 0 {
		return path
	}
	at := func(p Point) Point { return Point{r.X + p.X*zoom, r.Y + p.Y*zoom} }
	start := at(pts[0])
	path.MoveTo(start.X, start.Y)
	if len(pts) == 1 {
		return path
	}
	rad := radius * zoom
	prev := start
	for i := 1; i < len(pts)-1; i++ {
		cur, next := at(pts[i]), at(pts[i+1])
		in, out := unit(sub(cur, prev)), unit(sub(next, cur))
		k := min(rad, pointDist(prev, cur)/3, pointDist(cur, next)/3)
		if k <= 0 || in.X == -out.X && in.Y == -out.Y {
			path.LineTo(cur.X, cur.Y)
		} else {
			path.LineTo(cur.X-in.X*k, cur.Y-in.Y*k)
			path.QuadTo(cur.X, cur.Y, cur.X+out.X*k, cur.Y+out.Y*k)
		}
		prev = cur
	}
	end := at(pts[len(pts)-1])
	path.LineTo(end.X, end.Y)
	return path
}

func sub(a, b Point) Point { return Point{a.X - b.X, a.Y - b.Y} }

func pointDist(a, b Point) float32 {
	return float32(math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)))
}

func unit(p Point) Point {
	d := pointDist(Point{}, p)
	if d == 0 {
		return Point{}
	}
	return Point{p.X / d, p.Y / d}
}

// along is the point a given length down the route, measured over its legs
// rather than in a straight line, so a place
// on a bent pipe is on the pipe.
func along(pts []Point, at float32) Point {
	if len(pts) == 0 {
		return Point{}
	}
	if at <= 0 {
		return pts[0]
	}
	for i := 1; i < len(pts); i++ {
		leg := pointDist(pts[i-1], pts[i])
		if at > leg {
			at -= leg
			continue
		}
		if leg <= 0 {
			return pts[i]
		}
		k := at / leg
		return Point{pts[i-1].X + (pts[i].X-pts[i-1].X)*k, pts[i-1].Y + (pts[i].Y-pts[i-1].Y)*k}
	}
	return pts[len(pts)-1]
}

// between is the piece of a route from
// one length to the next, which is how
// the tail of a flow is cut out of
// the pipe it runs along. The turns it
// holds between those lengths stay in it, so the piece bends where the pipe
// bends.
func between(pts []Point, from, to float32) []Point {
	if len(pts) < 2 || to <= from {
		return nil
	}
	out := []Point{along(pts, from)}
	var total float32
	for i := 1; i < len(pts); i++ {
		start := total
		total += pointDist(pts[i-1], pts[i])
		if start > from && start < to {
			out = append(out, pts[i-1])
		}
	}
	out = append(out, along(pts, to))
	return clean(out)
}

// dir is the way the polyline runs into its last point, or out of its
// first, as a unit vector: which way an arrowhead looks, and which way a
// flow goes.
func dir(pts []Point, atEnd bool) Point {
	if len(pts) < 2 {
		return Point{}
	}
	if atEnd {
		return unit(sub(pts[len(pts)-1], pts[len(pts)-2]))
	}
	return unit(sub(pts[1], pts[0]))
}

// linkHit is which pipe a place in the
// screen's own units is drawn on, or -1
// for none. What counts as close enough is the window's, about six DIPs,
// however small the screen is drawn, so a
// pipe is no harder to choose at a
// fifth of its size than at full, and a
// fat one is no easier to hit than a
// thin one by more than its own stroke.
func linkHit(links []drawnLink, zoom, x, y float32) int {
	if zoom <= 0 {
		return -1
	}
	at := Point{x, y}
	best, bestGap := -1, float32(math.MaxFloat32)
	for i, l := range links {
		reach := max(6, l.paint.Width*zoom+4) / zoom
		if gap := gapTo(l.pts, at); gap <= reach && gap < bestGap {
			best, bestGap = i, gap
		}
	}
	return best
}

// gapTo is how far a point is from a polyline: the least of its legs,
// each measured to the segment rather than to its line, so a pipe's end
// does not reach past itself.
func gapTo(pts []Point, at Point) float32 {
	best := float32(math.MaxFloat32)
	for i := 1; i < len(pts); i++ {
		if gap := gapToSeg(pts[i-1], pts[i], at); gap < best {
			best = gap
		}
	}
	return best
}

// gapToSeg is how far a point is from the segment from a to b: straight
// to it when it lies beside the run, and to whichever end it lies past.
func gapToSeg(a, b, at Point) float32 {
	run := sub(b, a)
	off := sub(at, a)
	len2 := run.X*run.X + run.Y*run.Y
	if len2 <= 0 {
		return pointDist(a, at)
	}
	t := (off.X*run.X + off.Y*run.Y) / len2
	switch {
	case t <= 0:
		return pointDist(a, at)
	case t >= 1:
		return pointDist(b, at)
	}
	return float32(math.Hypot(float64(off.X-run.X*t), float64(off.Y-run.Y*t)))
}
