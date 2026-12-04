package chart

import (
	"math"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// Line 绘制多条折线序列。等价于把所有序列 Kind 设为 KindLine 的 Composed。
func Line(c *ui.Context, series []Series, o Options) (ui.Element, error) {
	s := cloneSeries(series)
	for i := range s {
		s[i].Kind = KindLine
	}
	return renderCartesian(c, o, s)
}

// Area 绘制多条面积序列（从 y=0 基线填充）。
func Area(c *ui.Context, series []Series, o Options) (ui.Element, error) {
	s := cloneSeries(series)
	for i := range s {
		s[i].Kind = KindArea
	}
	return renderCartesian(c, o, s)
}

// Scatter 绘制多条散点序列。
func Scatter(c *ui.Context, series []Series, o Options) (ui.Element, error) {
	s := cloneSeries(series)
	for i := range s {
		s[i].Kind = KindScatter
	}
	return renderCartesian(c, o, s)
}

// Composed 按每条序列自身的 Kind 混合绘制（折线/面积/散点/柱）。
func Composed(c *ui.Context, series []Series, o Options) (ui.Element, error) {
	return renderCartesian(c, o, series)
}

// Bar 以类别轴绘制柱状图：data 每项为一个类别，高度为 Value。
func Bar(c *ui.Context, data []Datum, o Options) (ui.Element, error) {
	if len(data) == 0 {
		return ui.Box(c), nil
	}
	pal := theme.Palette(c)
	labels := make([]string, len(data))
	vals := make([]float64, len(data))
	for i, d := range data {
		labels[i] = d.Label
		vals[i] = d.Value
	}
	x := native.NewBand(labels...).Padding(0.2, 0.1)
	lo, hi := extent(vals)
	if lo > 0 {
		lo = 0
	}
	ys := native.NewLinear(lo, hi)
	if o.YNice > 0 {
		ys = ys.Nice(o.YNice)
	}
	axes := native.Axes{Left: yTicks(ys, o.YNice), Bottom: x.Ticks()}
	if o.XLabel != "" || o.YLabel != "" {
		axes.Label = axisLabel(c, pal)
	}
	return native.Plot(c, axes, func(area ui.Element) {
		if o.ShowGrid {
			Grid(c, area, axes.Left, pal.Border)
		}
		for i, d := range data {
			col := datumColor(c, data, i)
			native.Rect(c, x.Band(i), ys.Span(0, d.Value)).
				Background(col).Radius(3).Tooltip(d.Label + ": " + fmtNum(d.Value))
		}
		if o.State != nil {
			centers := make([]float32, len(data))
			for i := range data {
				centers[i] = x.At(i)
			}
			desc := func(i int) string {
				if i < 0 || i >= len(data) {
					return ""
				}
				return data[i].Label + ": " + fmtNum(data[i].Value)
			}
			if native.Select(c, area, &o.State.Selected, centers, desc) && o.OnSelect != nil {
				o.OnSelect(o.State.Selected)
			}
		}
	}).Height(o.height()).Gap(theme.Space(c, 2)).Label(o.AriaLabel), nil
}

// cloneSeries 复制序列切片，便于包装函数改写 Kind 而不影响调用方数据。
func cloneSeries(series []Series) []Series {
	out := make([]Series, len(series))
	copy(out, series)
	return out
}

// renderCartesian 是折线/面积/散点/组合图的共同实现：建坐标轴、可选网格、
// 逐序列绘制，以及可选的游标选择。返回原生 Plot 元素。
func renderCartesian(c *ui.Context, o Options, series []Series) (ui.Element, error) {
	if len(series) == 0 {
		return ui.Box(c), nil
	}
	pal := theme.Palette(c)

	xLo, xHi := xExtent(series)
	yLo, yHi := unionExtent(series)
	xLo, xHi = domainOf(o.XDomain, xLo, xHi)
	yLo, yHi = domainOf(o.YDomain, yLo, yHi)
	xs := native.NewLinear(xLo, xHi)
	ys := native.NewLinear(yLo, yHi)
	if o.YNice > 0 {
		ys = ys.Nice(o.YNice)
	}

	axes := native.Axes{
		Left:   yTicks(ys, o.YNice),
		Bottom: xTicks(xs, o.XNice),
	}
	if o.XLabel != "" || o.YLabel != "" {
		axes.Label = axisLabel(c, pal)
	}

	return native.Plot(c, axes, func(area ui.Element) {
		// 网格先画在底层。
		if o.ShowGrid {
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				for _, t := range axes.Left {
					p.Line(r.X, native.Y(r, t.At), r.X+r.W, native.Y(r, t.At), 1, pal.Border)
				}
			})
		}
		// 序列路径。
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			drawSeriesMarks(c, p, r, series, xs, ys, o)
		})
		// 交互选择 + 指示器。
		if o.State != nil && o.Indicator {
			drawSelection(c, area, o.State, series, xs, ys, pal, o)
		}
	}).Height(o.height()).Gap(theme.Space(c, 2)).Label(o.AriaLabel), nil
}

// drawSeriesMarks 在绘制区按 Kind 逐条绘制序列（跳过后隐藏的）。
func drawSeriesMarks(c *ui.Context, p *ui.Painter, r ui.Rect, series []Series, xs, ys native.Linear, o Options) {
	// 找最大点数用于估算柱宽。
	maxN := 0
	for _, s := range series {
		if !o.State.isHidden(indexOf(series, s)) && s.n() > maxN {
			maxN = s.n()
		}
	}
	for i, s := range series {
		if o.State.isHidden(i) || s.n() == 0 {
			continue
		}
		col := seriesColor(c, s, i)
		xfr := fracXs(xsOf(s), xs.Lo, xs.Hi)
		yfr := fracYs(s.Ys, ys.Lo, ys.Hi)
		switch s.Kind {
		case KindArea:
			path := native.Area(r, xfr, nil, yfr, s.Curve)
			p.FillPath(path, col.Alpha(0.25))
			p.StrokePath(native.Line(r, xfr, yfr, s.Curve), 2, col)
		case KindScatter:
			for k := range yfr {
				if math.IsNaN(float64(yfr[k])) {
					continue
				}
				d := float32(7)
				cx, cy := native.X(r, xfr[k]), native.Y(r, yfr[k])
				p.Fill(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, col, d/2)
			}
		case KindBar:
			w := barWidth(r.W, maxN)
			base := native.Y(r, clamp01(ys.At(0)))
			for k := range yfr {
				if math.IsNaN(float64(yfr[k])) {
					continue
				}
				cx := native.X(r, xfr[k])
				top := native.Y(r, yfr[k])
				x0, y0, hh := cx-w/2, minF(base, top), absF(base-top)
				p.Fill(ui.Rect{X: x0, Y: y0, W: w, H: hh}, col, 2)
			}
		default: // KindLine
			p.StrokePath(native.Line(r, xfr, yfr, s.Curve), 2, col)
		}
	}
}

// drawSelection 用原生 Select 绑定指针/键盘命中，绘制竖直游标、选中点与标签。
func drawSelection(c *ui.Context, area ui.Element, st *State, series []Series, xs, ys native.Linear, pal theme.Colors, o Options) {
	// 选取参考序列（第一条可见且非空的）。
	var ref *Series
	for i := range series {
		if !st.isHidden(i) && series[i].n() > 0 {
			ref = &series[i]
			break
		}
	}
	if ref == nil {
		return
	}
	xfr := fracXs(xsOf(*ref), xs.Lo, xs.Hi)
	desc := func(i int) string {
		if i < 0 || i >= ref.n() {
			return ""
		}
		return ref.Label + ": " + fmtNum(ref.Ys[i])
	}
	if native.Select(c, area, &st.Selected, xfr, desc) && o.OnSelect != nil {
		o.OnSelect(st.Selected)
	}
	if st.Selected < 0 || st.Selected >= ref.n() {
		return
	}
	yfr := fracYs(ref.Ys, ys.Lo, ys.Hi)
	si := st.Selected
	if math.IsNaN(float64(yfr[si])) {
		return
	}
	native.RuleX(c, xfr[si], 1).Background(pal.Border)
	col := seriesColor(c, *ref, indexOf(series, *ref))
	native.Point(c, xfr[si], yfr[si], 8, 8).Radius(4).Background(col).Label(desc(si))
	native.Anchor(c, xfr[si], yfr[si], ui.Center, ui.End, func() {
		ui.Text(c, desc(si)).NoWrap().
			Background(pal.Popover).TextColor(pal.PopoverFg).
			Padding(2, 6).Radius(theme.Radius(c, theme.RadiusSm))
	})
}

// yTicks/xTicks 返回刻度；count<=0 时给一组默认刻度。
func yTicks(ys native.Linear, count int) []native.Tick {
	if count <= 0 {
		count = 5
	}
	return ys.Ticks(count)
}

func xTicks(xs native.Linear, count int) []native.Tick {
	if count <= 0 {
		count = 5
	}
	return xs.Nice(count).Ticks(count)
}

// --- 小几何工具（纯函数，供单测） ---

func clamp01(v float32) float32 { return maxF(0, minF(1, v)) }

// barWidth 依据绘图宽度与点数估算柱像素宽（含内缩）。
func barWidth(areaW float32, n int) float32 {
	if n <= 0 || areaW <= 0 {
		return 8
	}
	w := areaW / float32(n) * 0.6
	return maxF(2, minF(w, 48))
}

// indexOf 返回序列在切片中的下标（按内容粗略匹配，供着色）。
func indexOf(series []Series, s Series) int {
	for i := range series {
		if series[i].Label == s.Label && len(series[i].Ys) == len(s.Ys) {
			return i
		}
	}
	return 0
}

func minF(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func absF(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
