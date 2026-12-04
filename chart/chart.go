// Package chart 提供建在原生 github.com/egoist/mygo/ui/chart 之上的图表族：
// 直角系（Line/Area/Bar/Scatter/Composed/Sparkline/LiveLine）、
// 极角系（Pie/Ring/Gauge/Radar/Funnel）与工具（网格/图例/游标/标注）。
//
// 本包不引入任何第三方图表库；刻度、域、下采样、堆叠、扇区命中都复用原生
// ui/chart 的成熟实现（native.Linear/Band/Pie/Sector/SliceAt/Select 等）。
// 域/刻度/命中测试等纯逻辑在本包内单测。颜色统一走 theme.SeriesColor。
package chart

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// Kind 是序列在 Composed 图中的绘制方式。
type Kind int

const (
	// KindLine 折线。
	KindLine Kind = iota
	// KindArea 面积（从基线填充）。
	KindArea
	// KindBar 柱（以带宽对齐，仅 Composed 内叠加用；独立柱图见 Bar）。
	KindBar
	// KindScatter 散点。
	KindScatter
)

// Series 是一条数据序列。Xs/Ys 等长；Xs 为 nil 时用索引作 x（等距类别轴）。
type Series struct {
	// Label 是序列名，用于图例、tooltip 与无障碍。
	Label string
	// Xs 是自变量的数值（时间/序号）；nil 表示按 0,1,2… 布局。
	Xs []float64
	// Ys 是因变量数值，决定高度/角度。
	Ys []float64
	// Color 覆盖默认分类色；nil 时用 theme.SeriesColor(索引)。
	Color *ui.Color
	// Curve 是折线/面积的插值方式；默认 native.CurveLinear。
	Curve native.Curve
	// Kind 是绘制方式，供 Composed 混合多条序列。
	Kind Kind
}

// n 返回序列点数。
func (s Series) n() int {
	if len(s.Ys) == 0 {
		return 0
	}
	return len(s.Ys)
}

// Datum 是一个带标签的分类数据点（Bar/Pie/Ring/Gauge/Funnel 用）。
type Datum struct {
	Label string
	Value float64
	Color *ui.Color
}

// State 是图表的交互状态：当前选中点、隐藏序列、以及供 Select 持有的句柄。
// 由调用方长期持有（放在 app 结构里），跨帧保存。
type State struct {
	// Selected 是当前命中的点索引；-1 表示无。
	Selected int
	// Hidden 是被图例关掉、不绘制的序列索引集合。
	Hidden map[int]bool
	// Handle 供原生 Select 绑定区域身份。
	Handle ui.Handle
	// GaugeColor 覆盖仪表进度弧颜色；nil 用分类色。
	GaugeColor *ui.Color
	// LineColor 覆盖 Sparkline 线色；nil 用 Primary。
	LineColor *ui.Color
	// Live 是 LiveLine 的时间序列窗口，由调用方追加。
	Live []float64
	// BrushAnchor 记录刷选拖拽起点分数；nil 表示未拖拽。
	BrushAnchor *float32
}

// NewState 返回一个 Selected=-1、Hidden 已初始化的空状态。
func NewState() *State {
	return &State{Selected: -1, Hidden: map[int]bool{}}
}

// isHidden 报告序列 i 是否被隐藏（nil 状态视为不隐藏）。
func (st *State) isHidden(i int) bool {
	return st != nil && st.Hidden[i]
}

// Options 是所有图表共用的构造参数。
type Options struct {
	// Height 是绘图区高度（DIP）；0 使用 240。
	Height float32
	// Width 是绘图区宽度（DIP），仅 Sparkline 用；0 使用 120。
	Width float32
	// State 提供选中/隐藏与交互句柄；nil 时不启用选择指示器。
	State *State
	// Indicator 为 true 时绘制竖直游标 + 选中点（需 State）。
	Indicator bool
	// XDomain/XNice 覆盖自动 x 轴域与刻度取整。
	XDomain *[2]float64
	XNice   int
	// YDomain/YNice 覆盖自动 y 轴域与刻度取整。
	YDomain *[2]float64
	YNice   int
	// XLabel/YLabel 是轴标题。
	XLabel, YLabel string
	// ShowGrid 绘制网格线。
	ShowGrid bool
	// AriaLabel 是图表的无障碍名。
	AriaLabel string
	// OnSelect 在选中点变化时回调（需 State + Indicator）。
	OnSelect func(index int)
	// MaxPoints 是 LiveLine 滚动窗口保留的最大点数；0 使用 120。
	MaxPoints int
}

// height 返回绘图高度，缺省 240。
func (o Options) height() float32 {
	if o.Height <= 0 {
		return 240
	}
	return o.Height
}

// --- 纯逻辑：域与刻度 ---

// extent 返回 ys 的有限值 [min,max]，忽略 NaN/Inf。全空或无有限值时回退 [0,1]。
// 纯函数，供单测。
func extent(ys []float64) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	any := false
	for _, v := range ys {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		if !any {
			lo, hi = v, v
			any = true
			continue
		}
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	if !any {
		return 0, 1
	}
	if lo == hi {
		// 常数序列：撑开一点避免除零。
		if lo == 0 {
			return 0, 1
		}
		return lo - math.Abs(lo)*0.1, hi + math.Abs(hi)*0.1
	}
	return lo, hi
}

// unionExtent 求多条序列 y 的并集域。
func unionExtent(series []Series) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	any := false
	for _, s := range series {
		l, h := extent(s.Ys)
		if !any {
			lo, hi, any = l, h, true
			continue
		}
		lo = math.Min(lo, l)
		hi = math.Max(hi, h)
	}
	if !any {
		return 0, 1
	}
	return lo, hi
}

// xExtent 求序列 x 的域；Xs 为空时按点数 0..n-1。
func xExtent(series []Series) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	n := 0
	for _, s := range series {
		if s.Xs == nil {
			if s.n() > n {
				n = s.n()
			}
			continue
		}
		for _, x := range s.Xs {
			if math.IsNaN(x) || math.IsInf(x, 0) {
				continue
			}
			if x < lo {
				lo = x
			}
			if x > hi {
				hi = x
			}
		}
	}
	if math.IsInf(lo, 1) {
		if n == 0 {
			n = 1
		}
		return 0, float64(n - 1)
	}
	if lo == hi {
		return lo - 1, hi + 1
	}
	return lo, hi
}

// xsOf 返回序列 s 的 x 数值切片；s.Xs 为 nil 时用 0..n-1。
func xsOf(s Series) []float64 {
	if s.Xs != nil {
		return s.Xs
	}
	out := make([]float64, s.n())
	for i := range out {
		out[i] = float64(i)
	}
	return out
}

// fracYs 把 y 数值用给定域映射成原生需要的 0..1 分数切片。
func fracYs(ys []float64, lo, hi float64) []float32 {
	scale := native.NewLinear(lo, hi)
	out := make([]float32, len(ys))
	for i, v := range ys {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			out[i] = float32(math.NaN())
			continue
		}
		out[i] = scale.At(v)
	}
	return out
}

// fracXs 把 x 数值用给定域映射成 0..1 分数切片。
func fracXs(xs []float64, lo, hi float64) []float32 {
	scale := native.NewLinear(lo, hi)
	out := make([]float32, len(xs))
	for i, v := range xs {
		out[i] = scale.At(v)
	}
	return out
}

// seriesColor 返回某序列颜色：显式 Color 优先，否则分类色板。
func seriesColor(c *ui.Context, s Series, i int) ui.Color {
	if s.Color != nil {
		return *s.Color
	}
	return theme.SeriesColor(c, i)
}

// fmtNum 紧凑格式化数字用于 tooltip / 刻度标签，避免长小数。
func fmtNum(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "–"
	}
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.2f", v)
}

// domainOf 从 Options 覆盖或自动计算域。
func domainOf(override *[2]float64, autoLo, autoHi float64) (float64, float64) {
	if override != nil {
		return override[0], override[1]
	}
	return autoLo, autoHi
}

var _ = native.Nearest // 确保 native 引用不被 lint 掉（实际在别处使用）
