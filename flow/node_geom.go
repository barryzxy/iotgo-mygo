package flow

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rowWidth 为行横向所需：灯与标签并列，或标签与 tag 报的数字/文字分列两端。
// 按行实际字号测量，供网格计算节点可容纳列数。
func rowWidth(r rowView, size, gap, dot float32) float32 {
	label := ui.ShapeText(r.label, style.Of(style.FontSize(size)), 0).Width
	if r.kind == RowIndicator {
		return dot + gap + label
	}
	value := ui.ShapeText(r.text, style.Of(style.FontSize(size)), 0).Width
	w, _ := trendSize(size)
	if r.kind == RowTrend {
		return label + gap + w + gap + value
	}
	return label + gap + value
}

// gridColumns 为行铺开列数：最宽行能并排多少列，且不超过行数。单行宽于节点仍独占列，标签折行而非撑宽屏。
func gridColumns(widths []float32, width, gap float32) int {
	if len(widths) == 0 {
		return 1
	}
	widest := widths[0]
	for _, w := range widths[1:] {
		widest = max(widest, w)
	}
	if widest <= 0 || width <= 0 {
		return len(widths)
	}
	room := int((width + gap) / (widest + gap))
	return min(max(room, 1), len(widths))
}

// markAt 为节点内该尺寸标记的落点：形状实际绘制的首角，使台架灯在台上而非外框空角。
// taken 为已占位，会与之重叠的候选跳过：菱形无角，标记靠中以免叠；符号线稿无面，取近角墨迹。
func markAt(n *Node, r ui.Rect, radius, size, pad float32, taken ...Point) (float32, float32) {
	topLeft := Point{X: r.X + pad, Y: r.Y + pad}
	if n.Shape == ShapePath {
		sy := symbolPath(n.SVG)
		pins := []Point{topLeft, {X: r.X + r.W - pad, Y: r.Y + r.H - pad}}
		for _, target := range pins {
			x, y := target.X, target.Y
			if sy != nil {
				f := fitSymbol(n.SVGBox, sy.Box(), r)
				ink, inkY := sy.near(f, x, y)
				x, y = min(max(ink-size/2, r.X), r.X+r.W-size), min(max(inkY-size/2, r.Y), r.Y+r.H-size)
			}
			if !covers(size, Point{X: x, Y: y}, taken) {
				return x, y
			}
		}
		return pins[len(pins)-1].X, pins[len(pins)-1].Y
	}
	shape := shapeFor(n, r, radius)
	// 先四角（阅读顺序），再无角形状仍覆盖处：两靠中点、各边中点。
	edge := func(x, y float32) Point { return Point{X: x - size/2, Y: y - size/2} }
	spots := []Point{
		{X: r.X + r.W - pad - size, Y: r.Y + pad},
		topLeft,
		{X: r.X + r.W - pad - size, Y: r.Y + r.H - pad - size},
		{X: r.X + pad, Y: r.Y + r.H - pad - size},
		{X: r.X + r.W*0.33, Y: r.Y + r.H*0.33},
		{X: r.X + r.W*0.63, Y: r.Y + r.H*0.63},
		edge(r.X+r.W/2, r.Y+pad+size/2),
		edge(r.X+r.W/2, r.Y+r.H-pad-size/2),
		edge(r.X+pad+size/2, r.Y+r.H/2),
		edge(r.X+r.W-pad-size/2, r.Y+r.H/2),
	}
	fallback := topLeft
	found := false
	for _, p := range spots {
		if !shape.contains(p.X, p.Y) {
			continue
		}
		if !found {
			fallback, found = p, true
		}
		if !covers(size, p, taken) {
			return p.X, p.Y
		}
	}
	return fallback.X, fallback.Y
}

// covers 报告该尺寸标记是否会画在已有标记上。
func covers(size float32, at Point, taken []Point) bool {
	for _, p := range taken {
		if dx := at.X - p.X; dx > -size && dx < size {
			if dy := at.Y - p.Y; dy > -size && dy < size {
				return true
			}
		}
	}
	return false
}

// bracketSegs 为括号行上的支路线：自框中检点下来的竖线、横跨各项的横线、至各项的下垂刻度。项均分宽，中心与行布局一致。
func bracketSegs(w, h float32, items int) [][4]float32 {
	if items < 2 || w <= 0 || h <= 0 {
		return nil
	}
	mid := h / 2
	share := w / float32(items)
	at := func(i int) float32 { return (float32(i) + 0.5) * share }
	out := [][4]float32{{w / 2, 0, w / 2, mid}, {at(0), mid, at(items - 1), mid}}
	for i := 0; i < items; i++ {
		out = append(out, [4]float32{at(i), mid, at(i), h})
	}
	return out
}
