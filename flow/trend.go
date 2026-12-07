package flow

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// trendSize is the room a row's mini trend
// takes: about as wide as four of the
// row's words and no taller than one, which keeps it a shape to glance at
// rather than a chart to read.
func trendSize(size float32) (w, h float32) {
	return max(16, round(size*4)), max(6, round(size*1.3))
}

// trendLine is how thick a mini trend is
// drawn: thick enough to see on a dim
// screen, thin enough that its own height is not what the shape reads as.
func trendLine(h float32) float32 {
	return max(1, round(h/6))
}

// trendPoints is a mini trend inside the box it is drawn in: the readings set
// out over the width and squeezed between its edges by their own spread, so a
// number that never moved lies flat through the middle and one that doubled
// fills it. More readings than there are pixels are thinned out, keeping the
// newest of them, since segments narrower than the line are only noise.
func trendPoints(vals []float64, w, h float32) []Point {
	if len(vals) == 0 {
		return nil
	}
	if len(vals) == 1 {
		return []Point{{Y: h / 2}, {X: w, Y: h / 2}}
	}
	step := 1
	if w >= 2 {
		if thin := int(float32(len(vals)) / w); thin > 1 {
			step = thin
		}
	}
	taken := make([]int, 0, len(vals)/step+1)
	for i := 0; i < len(vals); i += step {
		taken = append(taken, i)
	}
	if taken[len(taken)-1] != len(vals)-1 {
		taken = append(taken, len(vals)-1)
	}
	lo, hi := vals[0], vals[0]
	for _, v := range vals {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	line := trendLine(h)
	span := max(0, h-line*2)
	out := make([]Point, 0, len(taken))
	for k, i := range taken {
		x := float32(k) / float32(len(taken)-1) * w
		y := float64(line + span/2)
		if hi > lo {
			y = float64(line) + float64(span)*(hi-vals[i])/(hi-lo)
		}
		out = append(out, Point{X: x, Y: round32(y)})
	}
	return out
}

// trendMark is a row's mini trend: its readings joined by one stroke of the
// row's own color. It asks for nothing and follows nothing, since the numbers
// it is drawn from were worked out before
// the frame, and a shape this small is
// not worth a pointer of its own.
func trendMark(vals []float64, size float32, color s.Color) ui.Element {
	w, h := trendSize(size)
	line := trendLine(h)
	return ui.Box().Key("trend").Style(s.Width(w), s.Height(h)).Draw(func(p *ui.Painter, r ui.Rect) {
		pts := trendPoints(vals, r.W, r.H)
		for i := 1; i < len(pts); i++ {
			p.Line(r.X+pts[i-1].X, r.Y+pts[i-1].Y, r.X+pts[i].X, r.Y+pts[i].Y, line, color)
		}
	})
}

// round32 is a coordinate brought to the whole pixel the screen draws on, so a
// trend that says the same number twice does
// not shift by a third of a line
// between one frame and the next.
func round32(v float64) float32 {
	return float32(math.Round(v))
}
