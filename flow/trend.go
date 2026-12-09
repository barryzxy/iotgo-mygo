package flow

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// trendSize 是行内迷你趋势占用的空间：宽约四个行文字、高不超过一行，
// 保持可扫一眼的形状而非细读图表。
func trendSize(size float32) (w, h float32) {
	return max(16, round(size*4)), max(6, round(size*1.3))
}

// trendLine 是迷你趋势的线宽：暗屏上能见，又细到高度不由线宽主导观感。
func trendLine(h float32) float32 {
	return max(1, round(h/6))
}

// trendPoints 在绘制框内生成迷你趋势：读数沿宽铺开，按自身跨度夹在上下沿之间，
// 不变则平穿中部，翻倍则撑满。点多于像素则抽稀并保留最新，比线窄的段只是噪声。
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

// trendMark 是行的迷你趋势：读数以行色一笔连成。不索要也不跟随事件，
// 因其数字在帧前已算好，且小到不值得独占指针。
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

// round32 将坐标对齐到屏幕绘制的整像素，
// 使两次相同读数的趋势不会在帧间挪三分之一线。
func round32(v float64) float32 {
	return float32(math.Round(v))
}
