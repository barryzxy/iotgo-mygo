package flow

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GridKind chooses the backdrop pattern drawn under the nodes.
type GridKind int

// The canvas backdrop patterns; GridNone is the zero value, so an editor
// that says nothing keeps the plain background it always had.
const (
	GridNone GridKind = iota
	GridDots
	GridLines
	GridCross
)

// gridStep is the world-space distance between lattice lines, so the pattern
// pans and zooms with the camera instead of sticking to the screen.
const gridStep = 40.0

// paintGrid fills the visible region with the chosen lattice. It bails once a
// cell would pack closer than a few device pixels, so zooming far out fades
// the pattern out on its own rather than smearing into solid ink.
func (v view) paintGrid(p *ui.Painter) {
	if v.grid == GridNone || v.size(gridStep) < 7 {
		return
	}
	tl := v.cam.ToWorld(Pt{})
	br := v.cam.ToWorld(Pt{X: float64(v.r.W), Y: float64(v.r.H)})
	ink := v.t.Border.Alpha(0.45)
	x0 := math.Floor(tl.X/gridStep) * gridStep
	y0 := math.Floor(tl.Y/gridStep) * gridStep
	if v.grid == GridLines {
		v.gridLines(p, x0, y0, br, ink)
		return
	}
	for x := x0; x <= br.X; x += gridStep {
		for y := y0; y <= br.Y; y += gridStep {
			v.gridMark(p, Pt{X: x, Y: y}, ink)
		}
	}
}

// gridLines strokes one line along every visible row and column.
func (v view) gridLines(p *ui.Painter, x0, y0 float64, br Pt, ink s.Color) {
	for x := x0; x <= br.X; x += gridStep {
		sx, _ := v.screen(Pt{X: x, Y: 0})
		p.Fill(ui.Rect{X: sx, Y: v.r.Y, W: 1, H: v.r.H}, ink, 0)
	}
	for y := y0; y <= br.Y; y += gridStep {
		_, sy := v.screen(Pt{X: 0, Y: y})
		p.Fill(ui.Rect{X: v.r.X, Y: sy, W: v.r.W, H: 1}, ink, 0)
	}
}

// gridMark draws the dots or cross tick that sits on one lattice crossing.
func (v view) gridMark(p *ui.Painter, w Pt, ink s.Color) {
	sx, sy := v.screen(w)
	switch v.grid {
	case GridDots:
		r := v.size(1.6)
		p.Fill(ui.Rect{X: sx - r, Y: sy - r, W: 2 * r, H: 2 * r}, ink, r)
	case GridCross:
		l := v.size(4)
		p.Fill(ui.Rect{X: sx - l, Y: sy, W: 2 * l, H: 1}, ink, 0)
		p.Fill(ui.Rect{X: sx, Y: sy - l, W: 1, H: 2 * l}, ink, 0)
	}
}
