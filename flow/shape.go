package flow

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// trapezoidInset is how much a trapezoid's right side is pulled in, as a
// share of its height at each end.
const trapezoidInset = 0.18

// pathFor returns a shape's outline inside r, in the coordinates a Draw
// callback paints in. An element asks the very path it painted whether a
// pointer is in it, so a triangle answers only where it paints and never
// for the box drawn around it.
func pathFor(kind ShapeKind, r ui.Rect, radius float32) *ui.Path {
	path := &ui.Path{}
	switch kind {
	case ShapeTriangle:
		path.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y+r.H/2).LineTo(r.X, r.Y+r.H).Close()
	case ShapeTriangleUp:
		path.MoveTo(r.X+r.W/2, r.Y).LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
	case ShapeTrapezoid:
		in := r.H * trapezoidInset
		path.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y+in).LineTo(r.X+r.W, r.Y+r.H-in).LineTo(r.X, r.Y+r.H).Close()
	case ShapeDiamond:
		path.MoveTo(r.X+r.W/2, r.Y).LineTo(r.X+r.W, r.Y+r.H/2).LineTo(r.X+r.W/2, r.Y+r.H).LineTo(r.X, r.Y+r.H/2).Close()
	case ShapeCircle:
		ellipse(path, r.X+r.W/2, r.Y+r.H/2, r.W/2, r.H/2)
	case ShapeRectRound, ShapeGroup:
		rrect(path, r, radius)
	default:
		rect(path, r)
	}
	return path
}

func rect(path *ui.Path, r ui.Rect) {
	path.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y).LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
}

// rrect traces a rectangle with corners of radius rad, which may not pass
// half its shorter side.
func rrect(path *ui.Path, r ui.Rect, radius float32) {
	rad := min(max(radius, 0), min(r.W, r.H)/2)
	if rad <= 0 {
		rect(path, r)
		return
	}
	x0, y0, x1, y1 := r.X, r.Y, r.X+r.W, r.Y+r.H
	path.MoveTo(x0+rad, y0)
	path.LineTo(x1-rad, y0).QuadTo(x1, y0, x1, y0+rad)
	path.LineTo(x1, y1-rad).QuadTo(x1, y1, x1-rad, y1)
	path.LineTo(x0+rad, y1).QuadTo(x0, y1, x0, y1-rad)
	path.LineTo(x0, y0+rad).QuadTo(x0, y0, x0+rad, y0)
	path.Close()
}

// ellipse traces the curve filling r's box, as Circle does a square one.
func ellipse(path *ui.Path, cx, cy, rx, ry float32) {
	const k = 0.5522847498
	path.MoveTo(cx+rx, cy)
	path.CubeTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	path.CubeTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	path.CubeTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	path.CubeTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	path.Close()
}

// anchorPoint is where a node's side meets its box, and its center is the
// middle of the box.
func anchorPoint(b Box, side Side) Point {
	switch side {
	case SideRight:
		return Point{b.Right(), b.Y + b.H/2}
	case SideTop:
		return Point{b.X + b.W/2, b.Y}
	case SideBottom:
		return Point{b.X + b.W/2, b.Bottom()}
	case SideCenter:
		return b.Center()
	}
	return Point{b.X, b.Y + b.H/2}
}

// outward is the way a lead leaves that
// side, and a center has no way of
// its own.
func outward(side Side) Point {
	switch side {
	case SideLeft:
		return Point{-1, 0}
	case SideTop:
		return Point{0, -1}
	case SideBottom:
		return Point{0, 1}
	case SideCenter:
		return Point{}
	}
	return Point{1, 0}
}

// shape is one node's outline for one rect: what a painter fills and
// strokes, and what says whether a pointer is in it. A symbol's own units
// are mapped into the rect before it is drawn rather than through a
// painter's transform, which scales the stroke along a path with the path:
// an antenna drawn at four times its units would otherwise be four times as
// thick as the pipes it joins.
type shape struct {
	path *ui.Path
	// cap ends a primitive's corners square, so a triangle keeps its
	// point, and a symbol's lines round, as line art is drawn.
	cap ui.LineCap
}

// shapeFor makes a node's outline for r, radius being the palette's corner
// for a rounded shape. Path data that will not parse falls back to a
// rectangle rather than take the screen down with it.
func shapeFor(n *Node, r ui.Rect, radius float32) shape {
	if n.Shape == ShapePath {
		if sym := symbolPath(n.SVG); sym != nil {
			return shape{path: sym.into(&ui.Path{}, fitSymbol(n.SVGBox, sym.Box(), r)), cap: ui.RoundCap}
		}
		return shape{path: pathFor(ShapeRect, r, radius), cap: ui.ButtCap}
	}
	return shape{path: pathFor(n.Shape, r, radius), cap: ui.ButtCap}
}

// fit is the map that puts a symbol's
// units into the rect it is drawn in:
// one scale, centered in the space left over.
type fit struct {
	k, dx, dy float32
	src       Point
}

// fitSymbol works the map out for a symbol of src, whose size falls back to
// the range its own data covers.
func fitSymbol(src, data Box, r ui.Rect) fit {
	if src.W <= 0 {
		src.X, src.W = data.X, data.W
	}
	if src.H <= 0 {
		src.Y, src.H = data.Y, data.H
	}
	if src.W <= 0 || src.H <= 0 || r.W <= 0 || r.H <= 0 {
		return fit{}
	}
	k := min(r.W/src.W, r.H/src.H)
	return fit{
		k:   k,
		dx:  r.X + (r.W-src.W*k)/2,
		dy:  r.Y + (r.H-src.H*k)/2,
		src: Point{src.X, src.Y},
	}
}

// at is where one of the symbol's points lands in the rect.
func (f fit) at(p Point) (float32, float32) {
	return f.dx + (p.X-f.src.X)*f.k, f.dy + (p.Y-f.src.Y)*f.k
}

// contains reports whether the point, in the rect's units, is inside the
// outline, as it is painted.
func (s shape) contains(x, y float32) bool { return s.path != nil && s.path.Contains(x, y) }

// paint fills the outline and strokes it, leaving either out when it is
// given no color to show in: a group's
// frame has no face, a symbol no fill.
func (s shape) paint(p *ui.Painter, fill, border style.Color, width float32) {
	if s.path == nil {
		return
	}
	if fill.A > 0 {
		p.FillPath(s.path, fill)
	}
	if border.A > 0 && width > 0 {
		p.StrokePath(s.path.Cap(s.cap), width, border)
	}
}
