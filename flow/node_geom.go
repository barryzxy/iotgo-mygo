package flow

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rowWidth is what a row asks for across: its lamp and its label set beside
// it, or its label and the number or
// word its tag reports at the other end.
// The words are measured as they are drawn, at the size the node's rows are
// set in, which is what tells a grid how many columns its node can hold.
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

// gridColumns is how many columns a node's rows are spread over: as many as
// the widest of them fits side by side across the width the node has, and
// never more than there are rows to fill.
// A row wider than its node on its
// own still gets a column of its own, where its label wraps rather than the
// screen be pushed out sideways.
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

// markAt is where a mark of that size sits inside a node: the first corner
// the shape actually paints, so a stage's lamp is on the stage rather than
// in the empty corner its bounding box leaves. What is already placed is
// given as taken, and a spot that would
// be drawn on top of it is passed
// over: a rhombus paints no corner and keeps its marks toward the middle,
// where two of them would otherwise sit on each other; a symbol is line art
// with no face at all, and sets what
// it wears on the ink nearest a corner.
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
	// The corners first, in the order a screen reads them, then the places
	// a shape with no corners to paint still covers: two toward the middle,
	// then the middle of each edge.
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

// covers reports whether a mark of that size would be drawn on top of one
// that is already there.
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

// bracketSegs is the branch line over a bracketed row: a riser down the
// middle from whatever the frame is checking, a span across the items it
// joins, and a tick down to each of them. The items share the width equally,
// so their centers are where the row puts them.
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
