package chart

import (
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// Sparkline 绘制一条无坐标轴的迷你线（含可选末点强调），适合放进 Statistic。
func Sparkline(c *ui.Context, ys []float64, o Options) (ui.Element, error) {
	pal := theme.Palette(c)
	h := o.Height
	if h <= 0 {
		h = 40
	}
	w := o.Width
	if w <= 0 {
		w = 120
	}
	lo, hi := extent(ys)
	sc := native.NewLinear(lo, hi)
	yfr := fracYs(ys, sc.Lo, sc.Hi)
	n := len(yfr)
	xfr := make([]float32, n)
	for i := range xfr {
		if n <= 1 {
			xfr[i] = 0
		} else {
			xfr[i] = float32(i) / float32(n-1)
		}
	}
	col := pal.Primary
	if o.State != nil && o.State.LineColor != nil {
		col = *o.State.LineColor
	}
	return ui.Box(c).Size(w, h).Label(o.AriaLabel).Draw(func(p *ui.Painter, r ui.Rect) {
		if n == 0 {
			return
		}
		path := native.Line(r, xfr, yfr, native.CurveLinear)
		p.StrokePath(path, 1.5, col)
		if n > 0 && o.Indicator {
			last := n - 1
			d := float32(4)
			cx, cy := native.X(r, xfr[last]), native.Y(r, yfr[last])
			p.Fill(ui.Rect{X: cx - d, Y: cy - d, W: 2 * d, H: 2 * d}, col, d)
		}
	}), nil
}

// LiveLine 绘制一条滚动实时线：把 State.Live 当作时间序列窗口，最新值在最右，
// 并高亮末点。调用方负责向 State.Live 追加数据（可配合定时器）。
func LiveLine(c *ui.Context, o Options) (ui.Element, error) {
	if o.State == nil {
		o.State = NewState()
	}
	max := o.MaxPoints
	if max <= 0 {
		max = 120
	}
	data := o.State.Live
	if len(data) > max {
		data = data[len(data)-max:]
	}
	if o.AriaLabel == "" {
		o.AriaLabel = "实时曲线"
	}
	o.Indicator = true
	return Sparkline(c, data, o)
}
