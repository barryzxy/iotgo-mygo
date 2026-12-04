package chart

import (
	"math"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// Pie 绘制饼图；data 的每个 Value 非负，占比自动归一。
func Pie(c *ui.Context, data []Datum, o Options) (ui.Element, error) {
	return donut(c, data, o, 0)
}

// Ring 绘制环形图（甜甜圈），inner 为内半径占外半径的比例。
func Ring(c *ui.Context, data []Datum, o Options) (ui.Element, error) {
	return donut(c, data, o, 0.62)
}

// donut 是 Pie/Ring 的共同实现：绘制扇区、悬停命中写回 State.Selected。
func donut(c *ui.Context, data []Datum, o Options, innerFrac float32) (ui.Element, error) {
	pal := theme.Palette(c)
	values := make([]float64, len(data))
	for i, d := range data {
		if d.Value > 0 {
			values[i] = d.Value
		}
	}
	slices := native.Pie(values, 0.015)
	size := o.height()
	box := ui.Box(c).Size(size, size).Label(o.AriaLabel)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		outer := minF(r.W, r.H) / 2
		inner := outer * innerFrac
		for i, sl := range slices {
			col := datumColor(c, data, i)
			if o.State != nil && o.State.Selected == i {
				col = col.Alpha(0.75)
			}
			p.FillPath(native.Sector(cx, cy, inner, outer, sl), col)
		}
	})
	box.Children(func() {
		if o.State != nil {
			hitDonut(box, slices, size, innerFrac, o.State, o.OnSelect)
			if si := o.State.Selected; si >= 0 && si < len(data) {
				li := data[si]
				native.Anchor(c, 0.5, 0.5, ui.Center, ui.Center, func() {
					ui.Text(c, li.Label+" "+fmtNum(li.Value)).NoWrap().
						TextColor(pal.PopoverFg).Background(pal.Popover).
						Padding(2, 6).Radius(theme.Radius(c, theme.RadiusSm))
				})
			}
		}
	})
	return box, nil
}

// hitDonut 依据指针相对圆心的位置做扇区命中测试。
func hitDonut(box ui.Element, slices []native.Slice, size float32, innerFrac float32, st *State, onSel func(int)) {
	x, y, over := box.PointerPosition()
	if !over {
		st.Selected = -1
		return
	}
	outer := size / 2
	inner := outer * innerFrac
	i, ok := native.SliceAt(slices, x-outer, y-outer, inner, outer)
	if ok && st.Selected != i {
		st.Selected = i
		if onSel != nil {
			onSel(i)
		}
	} else if !ok {
		st.Selected = -1
	}
}

// datumColor 返回某个 Datum 的颜色：显式 Color 优先，否则分类色板。
func datumColor(c *ui.Context, data []Datum, i int) ui.Color {
	if i < len(data) && data[i].Color != nil {
		return *data[i].Color
	}
	return theme.SeriesColor(c, i)
}

// Gauge 绘制径向仪表：value 落在 [min,max]，中心显示读数。
func Gauge(c *ui.Context, value, min, max float64, o Options) (ui.Element, error) {
	pal := theme.Palette(c)
	if max <= min {
		max = min + 1
	}
	f := (value - min) / (max - min)
	f = math.Max(0, math.Min(1, f))
	size := o.height()
	track := ui.Color(pal.Muted)
	prog := theme.SeriesColor(c, 0)
	if o.State != nil && o.State.GaugeColor != nil {
		prog = *o.State.GaugeColor
	}
	box := ui.Box(c).Size(size, size).Label(o.AriaLabel)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		outer := minF(r.W, r.H) / 2
		inner := outer * 0.7
		full := 2 * math.Pi
		p.FillPath(native.Sector(cx, cy, inner, outer, native.Slice{Start: 0, End: full}), track)
		p.FillPath(native.Sector(cx, cy, inner, outer, native.Slice{Start: 0, End: full * f}), prog)
	})
	box.Children(func() {
		native.Anchor(c, 0.5, 0.5, ui.Center, ui.Center, func() {
			ui.Text(c, fmtNum(value)).FontSize(theme.FontSize(c, 1.4)).TextColor(pal.Foreground)
		})
	})
	return box, nil
}

// Radar 绘制雷达图：labels 是各轴名称，series 每条的 Ys 与 labels 等长。
func Radar(c *ui.Context, labels []string, series []Series, o Options) (ui.Element, error) {
	pal := theme.Palette(c)
	size := o.height()
	n := len(labels)
	if n < 3 {
		return ui.Box(c).Size(size, size), nil
	}
	_, hi := unionExtent(series)
	if hi <= 0 {
		hi = 1
	}
	box := ui.Box(c).Size(size, size).Label(o.AriaLabel)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		outer := minF(r.W, r.H) / 2 * 0.82
		for ring := 1; ring <= 4; ring++ {
			drawPoly(p, cx, cy, outer*float32(ring)/4, n, pal.Border)
		}
		for i := 0; i < n; i++ {
			px, py := native.Polar(cx, cy, outer, axisAngle(i, n))
			p.Line(cx, cy, px, py, 1, pal.Border)
		}
		for si, s := range series {
			if o.State.isHidden(si) || len(s.Ys) < n {
				continue
			}
			col := seriesColor(c, s, si)
			var path *ui.Path
			for i := 0; i < n; i++ {
				vf := clamp01(float32(s.Ys[i] / hi))
				px, py := native.Polar(cx, cy, outer*vf, axisAngle(i, n))
				if i == 0 {
					path = (&ui.Path{}).MoveTo(px, py)
				} else {
					path = path.LineTo(px, py)
				}
			}
			path = path.Close()
			p.FillPath(path, col.Alpha(0.2))
			p.StrokePath(path, 2, col)
		}
	})
	box.Children(func() {
		for i, lab := range labels {
			px, py := native.Polar(0.5, 0.5, 0.46, axisAngle(i, n))
			native.Anchor(c, px, py, ui.Center, ui.Center, func() {
				ui.Text(c, lab).NoWrap().FontSize(theme.FontSize(c, 0.75)).TextColor(pal.MutedForeground)
			})
		}
	})
	return box, nil
}

// axisAngle 返回第 i 根轴的角度（从顶部顺时针），与 Pie/SliceAt 的角度约定一致。
func axisAngle(i, n int) float64 {
	return float64(i) / float64(n) * 2 * math.Pi
}

func drawPoly(p *ui.Painter, cx, cy, r float32, n int, col ui.Color) {
	var path *ui.Path
	for i := 0; i < n; i++ {
		px, py := native.Polar(cx, cy, r, axisAngle(i, n))
		if i == 0 {
			path = (&ui.Path{}).MoveTo(px, py)
		} else {
			path = path.LineTo(px, py)
		}
	}
	p.StrokePath(path.Close(), 1, col)
}

// Funnel 绘制漏斗图：按 data 顺序逐级收窄，每级梯形高度相等。
func Funnel(c *ui.Context, data []Datum, o Options) (ui.Element, error) {
	pal := theme.Palette(c)
	if len(data) == 0 {
		return ui.Box(c).Height(o.height()), nil
	}
	maxV := 0.0
	for _, d := range data {
		if d.Value > maxV {
			maxV = d.Value
		}
	}
	if maxV <= 0 {
		maxV = 1
	}
	size := o.height()
	rows := len(data)
	step := size / float32(rows)
	box := ui.Box(c).Width(0).Height(size).Label(o.AriaLabel)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		midX := r.X + r.W/2
		half := r.W / 2
		for i, d := range data {
			w0 := float32(d.Value/maxV) * half
			var w1 float32
			if i+1 < rows {
				w1 = float32(data[i+1].Value/maxV) * half
			}
			y0 := r.Y + float32(i)*step
			y1 := y0 + step
			path := (&ui.Path{}).
				MoveTo(midX-w0, y0).LineTo(midX+w0, y0).
				LineTo(midX+w1, y1).LineTo(midX-w1, y1).Close()
			p.FillPath(path, datumColor(c, data, i))
		}
	})
	box.Children(func() {
		for i, d := range data {
			fy := (float32(i) + 0.5) / float32(rows)
			native.Anchor(c, 0.5, fy, ui.Center, ui.Center, func() {
				ui.Text(c, d.Label+" "+fmtNum(d.Value)).NoWrap().
					TextColor(pal.PopoverFg).FontSize(theme.FontSize(c, 0.8))
			})
		}
	})
	return box, nil
}
