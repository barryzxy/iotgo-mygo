package chart

import (
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// SeriesColor 复用 theme 的分类色板，供调用方在图例外自绘时对齐配色。
func SeriesColor(c *ui.Context, index int) ui.Color { return theme.SeriesColor(c, index) }

// axisLabel 给 Plot 的刻度套上语义色与小字阶（XLabel/YLabel 存在时启用）。
func axisLabel(c *ui.Context, pal theme.Colors) func(native.Side, native.Tick) {
	return func(_ native.Side, t native.Tick) {
		ui.Text(c, t.Label).NoWrap().
			TextColor(pal.MutedForeground).FontSize(theme.FontSize(c, 0.75))
	}
}

// LegendItem 是图例的一项。
type LegendItem struct {
	Label string
	Color ui.Color
	// Hidden 表示该序列被关掉（点击图例切换）。
	Hidden bool
	// Index 是回传给 State.Hidden 的序列下标。
	Index int
}

// Legend 绘制一行可点击的图例：色块 + 名称，点击切换对应序列的显隐。
// state 为 nil 时仅静态展示。
func Legend(c *ui.Context, items []LegendItem, state *State) ui.Element {
	pal := theme.Palette(c)
	return ui.Row(c).Gap(theme.Space(c, 3)).AlignItems(ui.Center).Wrap().Children(func() {
		for _, it := range items {
			hidden := state != nil && state.Hidden[it.Index]
			fg := pal.Foreground
			if hidden {
				fg = pal.MutedForeground
			}
			row := ui.Row(c).Gap(theme.Space(c, 1)).AlignItems(ui.Center)
			if state != nil {
				row = row.Cursor(ui.CursorPointer)
			}
			row.Label(it.Label).Tooltip(it.Label).Children(func() {
				sw := ui.Box(c).Size(10, 10).Radius(2).Background(it.Color)
				if hidden {
					sw.Background(pal.Muted)
				}
				txt := ui.Text(c, it.Label).FontSize(theme.FontSize(c, 0.8)).TextColor(fg)
				if hidden {
					txt = txt.Strikethrough()
				}
			})
			if state != nil {
				i := it.Index
				row.OnClick(func() {
					if state.Hidden == nil {
						state.Hidden = map[int]bool{}
					}
					state.Hidden[i] = !state.Hidden[i]
				})
			}
		}
	})
}

// LegendFor 由序列列表生成图例项（配色与图形一致）。
func LegendFor(c *ui.Context, series []Series) []LegendItem {
	out := make([]LegendItem, len(series))
	for i, s := range series {
		out[i] = LegendItem{Label: s.Label, Color: seriesColor(c, s, i), Index: i}
	}
	return out
}

// Background 给绘图区铺一层卡片底，作为 area 的首个子绘制回调。
func Background(c *ui.Context, area ui.Element, color ui.Color, radius float32) {
	area.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, color, radius)
	})
}

// Grid 在绘图区按刻度绘制水平网格线。
func Grid(c *ui.Context, area ui.Element, ticks []native.Tick, color ui.Color) {
	area.Draw(func(p *ui.Painter, r ui.Rect) {
		for _, t := range ticks {
			y := native.Y(r, t.At)
			p.Line(r.X, y, r.X+r.W, y, 1, color)
		}
	})
}

// Annotation 是一条水平阈值线（如目标线、警戒线）。
type Annotation struct {
	// Value 是 y 域内的数值。
	Value float64
	// Color 为 nil 时用 Danger。
	Color *ui.Color
	// Label 是阈值说明（tooltip / 无障碍）。
	Label string
}

// Tooltip 在绘图区 (x,y) 分数处锦定一个小浮层标签（用于选中点、图例悬停等）。
// 在 Plot 的 build(area) 内调用，作为 area 的子。
func Tooltip(c *ui.Context, x, y float32, text string) {
	if text == "" {
		return
	}
	pal := theme.Palette(c)
	native.Anchor(c, x, y, ui.Center, ui.End, func() {
		ui.Text(c, text).NoWrap().TextColor(pal.PopoverFg).Background(pal.Popover).
			Padding(2, 6).Radius(theme.Radius(c, theme.RadiusSm)).
			FontSize(theme.FontSize(c, 0.8)).Label(text)
	})
}

// Downsample 对按分数 x 轴的等距采样序列做 min/max 降采样，保留波形特征。
// 封装原生 chart.MinMax：返回降采样后的 (xs, ys)，点数 <= 2*pixelWidth。
func Downsample(xs, ys []float32, pixelWidth int) ([]float32, []float32) {
	if pixelWidth <= 0 || len(xs) <= 2*pixelWidth {
		return xs, ys
	}
	dx := make([]float32, 2*pixelWidth)
	dy := make([]float32, 2*pixelWidth)
	return native.MinMax(dx, dy, xs, ys, pixelWidth)
}

// Annotations 在绘图区按 y 分数绘制若干水平阈值线及其标签。
func Annotations(c *ui.Context, area ui.Element, anns []Annotation, ys native.Linear, pal theme.Colors) {
	for _, a := range anns {
		col := pal.Danger
		if a.Color != nil {
			col = *a.Color
		}
		f := clamp01(ys.At(a.Value))
		native.RuleY(c, f, 1).Background(col).Tooltip(a.Label)
		if a.Label != "" {
			native.Anchor(c, 0.99, f, ui.End, ui.End, func() {
				ui.Text(c, a.Label).NoWrap().FontSize(theme.FontSize(c, 0.7)).TextColor(col)
			})
		}
	}
}

// Brush 是一条可拖拽的水平范围选择器：在轨道上按下并拖动，把选中的
// [0,1] 分数窗口写回 window（lo<hi）。调用方需长期持有同一个 *Brush。
type Brush struct {
	// Height 是轨道高度，缺省 24。
	Height float32
	// Handle 绑定轨道身份，供跨帧拖拽。
	Handle ui.Handle
	// OnChange 在窗口变化时回调。
	OnChange func()
	// anchor 记录拖拽起点（内部）。
	anchor *float32
}

// DrawBrush 在 area 内绘制一条可拖拽刷选轨道，并把选中窗口写回 *window。
func DrawBrush(c *ui.Context, area ui.Element, b *Brush, window *[2]float32) {
	pal := theme.Palette(c)
	h := b.Height
	if h <= 0 {
		h = 24
	}
	// 在 area 的子构建回调里创建轨道，并捕获到 track 供后续指针查询。
	var track ui.Element
	area.Children(func() {
		track = ui.Box(c).Width(0).Height(h).Radius(4).Background(pal.Muted).Cursor(ui.CursorPointer)
		track.Bind(&b.Handle)
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			if window == nil {
				return
			}
			x0 := r.X + window[0]*r.W
			x1 := r.X + window[1]*r.W
			p.Fill(ui.Rect{X: x0, Y: r.Y, W: x1 - x0, H: r.H}, pal.Primary.Alpha(0.35), 4)
			p.Fill(ui.Rect{X: x0 - 2, Y: r.Y, W: 4, H: r.H}, pal.Primary, 2)
			p.Fill(ui.Rect{X: x1 - 2, Y: r.Y, W: 4, H: r.H}, pal.Primary, 2)
		})
	})
	if window != nil {
		x, _, over := track.PointerPosition()
		w := track.Bounds().W
		if over && track.Pressed() && w > 0 {
			f := clamp01(x / w)
			if b.anchor == nil {
				a := f
				b.anchor = &a
			}
			lo := minF(*b.anchor, f)
			hi := maxF(*b.anchor, f)
			if window[0] != lo || window[1] != hi {
				window[0], window[1] = lo, hi
				if b.OnChange != nil {
					b.OnChange()
				}
			}
		} else {
			b.anchor = nil
		}
	}
}
