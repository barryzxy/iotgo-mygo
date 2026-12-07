package flow

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Packet motion sizing, in DIPs, and the clock cadence it advances on.
const (
	edPacketR     = 3.0
	edPacketTick  = 33 * time.Millisecond
	edPacketSpan  = 2400 * time.Millisecond
	edPacketZoom  = 0.4
	edPacketTrail = 0.1
)

// packetPhase gives a marker's position along an edge, in [0,1). It reads the
// frame clock so motion is smooth, and a seed desyncs neighbouring edges so
// they do not march in lockstep. The seed is an edge index, not wall time.
func packetPhase(now time.Time, seed int) float64 {
	p := float64(now.UnixNano()) / float64(edPacketSpan)
	p += float64(seed) * 0.137
	return p - math.Floor(p)
}

// pathLength sums the segments of a screen polyline, in drawing units.
func pathLength(pts [][2]float32) float64 {
	var total float64
	for i := 1; i < len(pts); i++ {
		dx := float64(pts[i][0] - pts[i-1][0])
		dy := float64(pts[i][1] - pts[i-1][1])
		total += math.Hypot(dx, dy)
	}
	return total
}

// pointAt walks fraction t of a polyline and returns the screen point there.
func pointAt(pts [][2]float32, t float64) (float32, float32) {
	if len(pts) == 0 {
		return 0, 0
	}
	target := t * pathLength(pts)
	var acc float64
	for i := 1; i < len(pts); i++ {
		dx := float64(pts[i][0] - pts[i-1][0])
		dy := float64(pts[i][1] - pts[i-1][1])
		seg := math.Hypot(dx, dy)
		if seg == 0 {
			continue
		}
		if acc+seg >= target {
			f := (target - acc) / seg
			return float32(float64(pts[i-1][0]) + f*dx), float32(float64(pts[i-1][1]) + f*dy)
		}
		acc += seg
	}
	last := pts[len(pts)-1]
	return last[0], last[1]
}

// packet draws a travelling dot, and a dim tail behind it, on one edge path.
func (v view) packet(p *ui.Painter, pts [][2]float32, ink s.Color, phase float64) {
	r := v.size(edPacketR)
	if px, py := pointAt(pts, wrapPhase(phase-edPacketTrail)); px != 0 || py != 0 {
		p.Fill(ui.Rect{X: px - r*0.6, Y: py - r*0.6, W: 1.2 * r, H: 1.2 * r}, ink.Alpha(0.4), 0.6*r)
	}
	hx, hy := pointAt(pts, phase)
	p.Fill(ui.Rect{X: hx - r, Y: hy - r, W: 2 * r, H: 2 * r}, ink, r)
}

// wrapPhase folds a phase back into [0,1) after subtracting the tail offset.
func wrapPhase(t float64) float64 { return t - math.Floor(t) }

// edgePath routes an edge into a screen polyline for packet drawing.
func (v view) edgePath(g *FlowGraph, e FlowEdge, a, b int) [][2]float32 {
	from, to := g.edgePorts(a, b, e.SourcePort, e.TargetPort)
	return v.path(from, to)
}
