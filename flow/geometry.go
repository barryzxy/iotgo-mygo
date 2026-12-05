// Package flow holds the math behind a node editor.
package flow

import "math"

// Pt is a point in world or screen space.
type Pt struct{ X, Y float64 }

// Camera maps world space onto screen space.
type Camera struct {
	// Pan is the screen-space translation.
	Pan Pt
	// Zoom is the scale factor; one is natural size.
	Zoom float64
}

// Default returns a camera at natural scale.
func Default() Camera { return Camera{Zoom: 1} }

// ToScreen turns a world point into a screen point.
func (c Camera) ToScreen(p Pt) Pt {
	return Pt{X: p.X*c.Zoom + c.Pan.X, Y: p.Y*c.Zoom + c.Pan.Y}
}

// ToWorld turns a screen point into a world point.
func (c Camera) ToWorld(p Pt) Pt {
	zoom := c.Zoom
	if zoom == 0 {
		zoom = 1
	}
	return Pt{X: (p.X - c.Pan.X) / zoom, Y: (p.Y - c.Pan.Y) / zoom}
}

// ZoomAt scales around a screen point, holding it fixed.
func (c Camera) ZoomAt(factor float64, focus Pt) Camera {
	zoom := c.Zoom * factor
	pan := Pt{X: focus.X - (focus.X-c.Pan.X)*factor, Y: focus.Y - (focus.Y-c.Pan.Y)*factor}
	return Camera{Pan: pan, Zoom: zoom}
}

// ZoomTo rescales so Zoom becomes want, keeping the viewport center still.
func (c Camera) ZoomTo(want float64, vw, vh float64) Camera {
	if want <= 0 || c.Zoom <= 0 {
		return c
	}
	return c.ZoomAt(want/c.Zoom, Pt{X: vw / 2, Y: vh / 2})
}

// Fit pans and scales so the world box lo..hi sits inside a vw by vh
// viewport with margin DIPs of slack on every side.
func (c Camera) Fit(lo, hi Pt, vw, vh, margin float64) Camera {
	ex, ey := max(hi.X-lo.X, 1e-6), max(hi.Y-lo.Y, 1e-6)
	zoom := min((vw-2*margin)/ex, (vh-2*margin)/ey)
	if zoom <= 0 {
		zoom = 0.01
	}
	mid := Pt{X: (lo.X + hi.X) / 2, Y: (lo.Y + hi.Y) / 2}
	return Camera{Pan: Pt{X: vw/2 - mid.X*zoom, Y: vh/2 - mid.Y*zoom}, Zoom: zoom}
}

// CenterOn pans so the world point w lands at the viewport center.
func (c Camera) CenterOn(w Pt, vw, vh float64) Camera {
	return Camera{Pan: Pt{X: vw/2 - w.X*c.Zoom, Y: vh/2 - w.Y*c.Zoom}, Zoom: c.Zoom}
}

// EdgeKind selects how an edge is routed between ports.
type EdgeKind int

// The routing kinds a flow edge may take.
const (
	EdgeStraight EdgeKind = iota
	EdgeBezier
	EdgeStep
)

// Bezier returns control points for a horizontal cubic edge.
func Bezier(from, to Pt) (Pt, Pt) {
	off := math.Abs(to.X-from.X) * 0.5
	if off < 24 {
		off = 24
	}
	return Pt{X: from.X + off, Y: from.Y}, Pt{X: to.X - off, Y: to.Y}
}

// CubicAt evaluates a cubic curve at t within [0,1].
func CubicAt(p0, c1, c2, p1 Pt, t float64) Pt {
	u := 1 - t
	a, b := u*u*u, 3*u*u*t
	cc, d := 3*u*t*t, t*t*t
	return Pt{X: a*p0.X + b*c1.X + cc*c2.X + d*p1.X, Y: a*p0.Y + b*c1.Y + cc*c2.Y + d*p1.Y}
}

// SampleCubic flattens a cubic curve into n plus one points.
func SampleCubic(p0, c1, c2, p1 Pt, n int) []Pt {
	if n < 1 {
		n = 1
	}
	out := make([]Pt, n+1)
	for i := 0; i <= n; i++ {
		out[i] = CubicAt(p0, c1, c2, p1, float64(i)/float64(n))
	}
	return out
}

// Route returns the polyline for one edge of a kind.
func Route(kind EdgeKind, from, to Pt, steps int) []Pt {
	switch kind {
	case EdgeBezier:
		c1, c2 := Bezier(from, to)
		return SampleCubic(from, c1, c2, to, steps)
	case EdgeStep:
		mid := (from.X + to.X) / 2
		return []Pt{from, {X: mid, Y: from.Y}, {X: mid, Y: to.Y}, to}
	default:
		return []Pt{from, to}
	}
}

// InRect reports whether p lies inside the box bounds.
func InRect(p, min, max Pt) bool {
	return p.X >= min.X && p.X <= max.X && p.Y >= min.Y && p.Y <= max.Y
}
