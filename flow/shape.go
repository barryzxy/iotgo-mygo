package flow

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// trapezoidInset 为梯形右侧内收量，按各端高度比例计。
const trapezoidInset = 0.18

// pathFor 在 r 内返回形状轮廓，坐标系同 Draw 回调。元素用所绘路径答指针命中，
// 故三角形只在绘制处响应，不为外框应答。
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

// rrect 描圆角矩形，半径 rad 不得超过较短边的一半。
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

// ellipse 描填充 r 外接框的曲线，同 Circle 对方框所做。
func ellipse(path *ui.Path, cx, cy, rx, ry float32) {
	const k = 0.5522847498
	path.MoveTo(cx+rx, cy)
	path.CubeTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	path.CubeTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	path.CubeTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	path.CubeTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	path.Close()
}

// anchorPoint 为节点侧面与框的交点；中心为框中点。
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

// outward 为引线离开该侧的方向；中心无方向。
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

// shape 是单节点单 rect 的轮廓：绘制填充描边与指针命中。符号自有单位在绘制前映射进 rect，
// 而非 painter 变换——否则路径随变换缩线宽，四倍单位的会比所连管粗四倍。
type shape struct {
	path *ui.Path
	// cap 令基元角方（三角形保尖）、符号线圆（线稿惯例）。
	cap ui.LineCap
}

// shapeFor 为 r 生成节点轮廓，radius 为圆角形的 palette 角半径。无法解析的路径数据退回矩形，以免拖垮整屏。
func shapeFor(n *Node, r ui.Rect, radius float32) shape {
	if n.Shape == ShapePath {
		if sym := symbolPath(n.SVG); sym != nil {
			return shape{path: sym.into(&ui.Path{}, fitSymbol(n.SVGBox, sym.Box(), r)), cap: ui.RoundCap}
		}
		return shape{path: pathFor(ShapeRect, r, radius), cap: ui.ButtCap}
	}
	return shape{path: pathFor(n.Shape, r, radius), cap: ui.ButtCap}
}

// fit 将符号单位映射进绘制 rect：统一缩放，居中于余量。
type fit struct {
	k, dx, dy float32
	src       Point
}

// fitSymbol 为 src 符号计算映射；尺寸缺省用路径数据范围。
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

// at 为符号某点在 rect 中的落点。
func (f fit) at(p Point) (float32, float32) {
	return f.dx + (p.X-f.src.X)*f.k, f.dy + (p.Y-f.src.Y)*f.k
}

// contains 报告 rect 单位中的点是否在所绘轮廓内。
func (s shape) contains(x, y float32) bool { return s.path != nil && s.path.Contains(x, y) }

// paint 填充并描边轮廓；无色则跳过：组框无面，符号不填充。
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
