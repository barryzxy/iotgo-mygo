package flow

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// epsilon 为路由两点可视为同点的距离：过短段不画却弄脏两侧拐角。
const epsilon = 0.01

// resolvePort 给出端口位置及引线离开方式。画布点无方向；不在屏上的节点无答。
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

// route 为连线折线（画面单位）：给定途经点、自端口垂直出再按路由拐轴，或两端口直线。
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

// orthogonalAt 报告两端口是否已在轴上对齐，此时正交运行即直线，stub 无益。
func orthogonalAt(from, to Point) bool {
	return math.Abs(float64(from.X-to.X)) < epsilon || math.Abs(float64(from.Y-to.Y)) < epsilon
}

// orthogonal 自一端口至另一：各侧出、轴间走、再入第二端口。两端 stub 是拐弯前所需直行。
func orthogonal(from Point, fromSide Side, to Point, toSide Side, stub float32) []Point {
	a, fromH := depart(from, fromSide, to, stub)
	b, toH := depart(to, toSide, from, stub)
	pts := []Point{from, a, b, to}
	switch {
	case fromH && toH:
		// 侧对侧：经中段横坐标。
		mid := (a.X + b.X) / 2
		pts = []Point{from, a, {mid, a.Y}, {mid, b.Y}, b, to}
	case !fromH && !toH:
		// 上下对上下：经中段高度。
		mid := (a.Y + b.Y) / 2
		pts = []Point{from, a, {a.X, mid}, {b.X, mid}, b, to}
	case fromH:
		// 先横出，再竖入对方口。
		pts = []Point{from, a, {b.X, a.Y}, b, to}
	default:
		pts = []Point{from, a, {a.X, b.Y}, b, to}
	}
	return pts
}

// depart 为引线自端口首段落点及所在轴：侧面垂直出；无侧面者沿与对方差更大的轴。
func depart(p Point, side Side, other Point, stub float32) (Point, bool) {
	if side == SideCenter {
		d := lead(p, other, stub)
		return d, d.X != p.X
	}
	o := outward(side)
	return Point{p.X + o.X*stub, p.Y + o.Y*stub}, o.X != 0
}

// lead 为无侧面端口的首段：直指对方，沿相差更大的轴走 stub。
func lead(from, to Point, stub float32) Point {
	if math.Abs(float64(to.X-from.X)) >= math.Abs(float64(to.Y-from.Y)) {
		return Point{from.X + float32(math.Copysign(float64(stub), float64(to.X-from.X))), from.Y}
	}
	return Point{from.X, from.Y + float32(math.Copysign(float64(stub), float64(to.Y-from.Y)))}
}

func l1(a, b Point) float32 {
	return float32(math.Abs(float64(a.X-b.X)) + math.Abs(float64(a.Y-b.Y)))
}

// clean 去掉与邻点重合及夹在邻点连线上的点，使对齐端口保留四拐而非永不转的六拐。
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

// straight 报告 b 是否在 a 到 c 线段上（含作者落点舍入容差）。
func straight(a, b, c Point) bool {
	if a == c {
		return true
	}
	return math.Abs(float64((c.X-a.X)*(b.Y-a.Y)-(c.Y-a.Y)*(b.X-a.X))) < epsilon*float64(l1(a, c)) &&
		b.X >= min(a.X, c.X)-epsilon && b.X <= max(a.X, c.X)+epsilon &&
		b.Y >= min(a.Y, c.Y)-epsilon && b.Y <= max(a.Y, c.Y)+epsilon
}

// routePath 将折线描成 path：画面单位点映射到 r×zoom，角由 radius 圆角，过短段放弃圆角。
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

// along 为沿路由给定长度处的点，按折线腿累加而非直线，弯管上的点留在管上。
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

// between 为路由上一段长度区间的片段，用于从管上切出流动尾。两长度间的拐点保留，片段随管弯。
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

// dir 为折线进入末点或离开首点的单位方向：箭头朝向与流动方向。
func dir(pts []Point, atEnd bool) Point {
	if len(pts) < 2 {
		return Point{}
	}
	if atEnd {
		return unit(sub(pts[len(pts)-1], pts[len(pts)-2]))
	}
	return unit(sub(pts[1], pts[0]))
}

// linkHit 为画面单位某点所绘管线索引，无则 -1。容差约六 DIP（窗口），与缩放无关，
// 五分之一尺寸与满尺寸同样好点，粗线不比细线更易超过线宽本身。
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

// gapTo 为点到折线的最短距离：各段到线段而非无限直线，管端不延伸超出自身。
func gapTo(pts []Point, at Point) float32 {
	best := float32(math.MaxFloat32)
	for i := 1; i < len(pts); i++ {
		if gap := gapToSeg(pts[i-1], pts[i], at); gap < best {
			best = gap
		}
	}
	return best
}

// gapToSeg 为点到 a–b 线段的距离：旁侧垂距，越过端点则到较近端。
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
