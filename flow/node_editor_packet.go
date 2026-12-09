package flow

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 数据包运动尺寸（DIPs）及其推进的时钟节拍。
const (
	edPacketR     = 3.0
	edPacketTick  = 33 * time.Millisecond
	edPacketSpan  = 2400 * time.Millisecond
	edPacketZoom  = 0.4
	edPacketTrail = 0.1
)

// packetPhase 给出标记在边上的位置，范围为 [0,1)。读取帧时钟使运动平滑，
// 种子使相邻边不同步以免齐步。种子是边索引，而非挂钟时间。
func packetPhase(now time.Time, seed int) float64 {
	p := float64(now.UnixNano()) / float64(edPacketSpan)
	p += float64(seed) * 0.137
	return p - math.Floor(p)
}

// pathLength 对屏幕折线的各段求和，单位为绘制单位。
func pathLength(pts [][2]float32) float64 {
	var total float64
	for i := 1; i < len(pts); i++ {
		dx := float64(pts[i][0] - pts[i-1][0])
		dy := float64(pts[i][1] - pts[i-1][1])
		total += math.Hypot(dx, dy)
	}
	return total
}

// pointAt 沿折线行走比例 t，返回该处屏幕点。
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

// packet 在一条边路径上绘制运动的点及其后方暗尾。
func (v view) packet(p *ui.Painter, pts [][2]float32, ink s.Color, phase float64) {
	r := v.size(edPacketR)
	if px, py := pointAt(pts, wrapPhase(phase-edPacketTrail)); px != 0 || py != 0 {
		p.Fill(ui.Rect{X: px - r*0.6, Y: py - r*0.6, W: 1.2 * r, H: 1.2 * r}, ink.Alpha(0.4), 0.6*r)
	}
	hx, hy := pointAt(pts, phase)
	p.Fill(ui.Rect{X: hx - r, Y: hy - r, W: 2 * r, H: 2 * r}, ink, r)
}

// wrapPhase 减去尾偏移后将相位折回 [0,1)。
func wrapPhase(t float64) float64 { return t - math.Floor(t) }

// edgePath 将边路由为屏幕折线，供 packet 绘制。
func (v view) edgePath(g *FlowGraph, e FlowEdge, a, b int) [][2]float32 {
	from, to := g.edgePorts(a, b, e.SourcePort, e.TargetPort)
	return v.path(from, to)
}
