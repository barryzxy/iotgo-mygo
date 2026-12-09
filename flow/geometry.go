// 节点编辑器背后的几何：点、相机、贝塞尔与命中。
package flow

import "math"

// Pt 是世界或屏幕空间中的点。
type Pt struct{ X, Y float64 }

// Camera 将世界空间映射到屏幕空间。
type Camera struct {
	// Pan 是屏幕空间的平移。
	Pan Pt
	// Zoom 是缩放因子；1 为自然尺寸。
	Zoom float64
}

// Default 返回自然缩放的 Camera。
func Default() Camera { return Camera{Zoom: 1} }

// ToScreen 将世界点转为屏幕点。
func (c Camera) ToScreen(p Pt) Pt {
	return Pt{X: p.X*c.Zoom + c.Pan.X, Y: p.Y*c.Zoom + c.Pan.Y}
}

// ToWorld 将屏幕点转为世界点。
func (c Camera) ToWorld(p Pt) Pt {
	zoom := c.Zoom
	if zoom == 0 {
		zoom = 1
	}
	return Pt{X: (p.X - c.Pan.X) / zoom, Y: (p.Y - c.Pan.Y) / zoom}
}

// ZoomAt 绕屏幕点缩放，保持该点固定。
func (c Camera) ZoomAt(factor float64, focus Pt) Camera {
	zoom := c.Zoom * factor
	pan := Pt{X: focus.X - (focus.X-c.Pan.X)*factor, Y: focus.Y - (focus.Y-c.Pan.Y)*factor}
	return Camera{Pan: pan, Zoom: zoom}
}

// ZoomTo 重缩放使 Zoom 变为 want，视口中心不动。
func (c Camera) ZoomTo(want float64, vw, vh float64) Camera {
	if want <= 0 || c.Zoom <= 0 {
		return c
	}
	return c.ZoomAt(want/c.Zoom, Pt{X: vw / 2, Y: vh / 2})
}

// Fit 平移并缩放，使世界框 lo..hi
// 落在 vw×vh 视口内，每边留 margin DIPs。
func (c Camera) Fit(lo, hi Pt, vw, vh, margin float64) Camera {
	ex, ey := max(hi.X-lo.X, 1e-6), max(hi.Y-lo.Y, 1e-6)
	zoom := min((vw-2*margin)/ex, (vh-2*margin)/ey)
	if zoom <= 0 {
		zoom = 0.01
	}
	mid := Pt{X: (lo.X + hi.X) / 2, Y: (lo.Y + hi.Y) / 2}
	return Camera{Pan: Pt{X: vw/2 - mid.X*zoom, Y: vh/2 - mid.Y*zoom}, Zoom: zoom}
}

// CenterOn 平移使世界点 w 落在视口中心。
func (c Camera) CenterOn(w Pt, vw, vh float64) Camera {
	return Camera{Pan: Pt{X: vw/2 - w.X*c.Zoom, Y: vh/2 - w.Y*c.Zoom}, Zoom: c.Zoom}
}

// EdgeKind 选择端口间边的路由方式。
type EdgeKind int

// 流程边可采用的路由种类。
const (
	EdgeStraight EdgeKind = iota
	EdgeBezier
	EdgeStep
)

// Bezier 返回水平三次边的控制点。
func Bezier(from, to Pt) (Pt, Pt) {
	off := math.Abs(to.X-from.X) * 0.5
	if off < 24 {
		off = 24
	}
	return Pt{X: from.X + off, Y: from.Y}, Pt{X: to.X - off, Y: to.Y}
}

// CubicAt 在 [0,1] 的 t 处求三次曲线值。
func CubicAt(p0, c1, c2, p1 Pt, t float64) Pt {
	u := 1 - t
	a, b := u*u*u, 3*u*u*t
	cc, d := 3*u*t*t, t*t*t
	return Pt{X: a*p0.X + b*c1.X + cc*c2.X + d*p1.X, Y: a*p0.Y + b*c1.Y + cc*c2.Y + d*p1.Y}
}

// SampleCubic 将三次曲线展平为 n+1 个点。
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

// Route 返回某种 kind 的一条边的折线。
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

// InRect 报告 p 是否在 box bounds 内。
func InRect(p, min, max Pt) bool {
	return p.X >= min.X && p.X <= max.X && p.Y >= min.Y && p.Y <= max.Y
}
