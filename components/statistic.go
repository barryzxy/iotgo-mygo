package components

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// StatisticTrend 表示指标变化的方向，决定趋势箭头与默认配色。
type StatisticTrend uint8

const (
	// TrendFlat 无方向，显示中性横杠。
	TrendFlat StatisticTrend = iota
	TrendUp
	TrendDown
)

// StatisticOptions 配置一个指标卡。Value/Prefix/Suffix/Delta 原样显示：
// 数字格式、单位与正负号由调用方决定，本组件不猜业务量纲。
// Delta 显示在数值下方并配 Trend 箭头；DeltaStatus 可覆盖 Trend 隐含的配色
// （默认涨=success、跌=danger），用于"成本上升其实是坏事"这类语义。
// Content 非空时在数值与变化之下绘制调用方内容（如迷你趋势线、进度条）。
type StatisticOptions struct {
	Label       string
	Value       string
	Prefix      string
	Suffix      string
	Delta       string
	Trend       StatisticTrend
	DeltaStatus theme.Status
	// Content 在指标下方绘制自定义内容；nil 时不占位。
	Content func()
}

// Statistic 渲染一个指标：标签、放大的数值（可带前后缀）、带箭头的变化量，
// 以及可选的自定义内容区。颜色全部来自 theme 语义 token。
//
// 调用前需给父容器 c.Key。趋势箭头是有无障碍名的图标，不裸用符号。
func Statistic(c *ui.Context, o StatisticOptions) ui.Element {
	p := theme.Palette(c)
	t := c.Theme()
	col := ui.Column(c).Gap(theme.Space(c, 1)).AlignItems(ui.Start).Grow(1).MinWidth(0)
	col.Children(func() {
		if o.Label != "" {
			ui.Text(c, o.Label).FontSize(t.Rem(0.85)).TextColor(p.MutedForeground).SingleLine()
		}
		// 数值行：可选前缀 + 大号数值 + 可选后缀。
		ui.Row(c).AlignItems(ui.End).Gap(theme.Space(c, 1)).Children(func() {
			if o.Prefix != "" {
				ui.Text(c, o.Prefix).FontSize(t.Rem(1)).TextColor(p.MutedForeground)
			}
			ui.Text(c, o.Value).Bold().FontSize(t.Rem(2)).TextColor(p.Foreground)
			if o.Suffix != "" {
				ui.Text(c, o.Suffix).FontSize(t.Rem(1)).TextColor(p.MutedForeground)
			}
		})
		if o.Delta != "" {
			icon, fg := trendIcon(p, o.Trend, o.DeltaStatus)
			ui.Row(c).AlignItems(ui.Center).Gap(theme.Space(c, 1)).Children(func() {
				ui.Icon(c, icon).Size(theme.Space(c, 4), theme.Space(c, 4)).TextColor(fg)
				ui.Text(c, o.Delta).FontSize(t.Rem(0.9)).TextColor(fg).SingleLine()
			})
		}
		if o.Content != nil {
			o.Content()
		}
	})
	return col
}

// trendIcon 选择趋势箭头与其颜色。涨默认 success、跌默认 danger、平为中性；
// 若 DeltaStatus 不是 StatusNeutral，则改用该状态色，覆盖方向隐含的语义。
func trendIcon(p theme.Colors, trend StatisticTrend, status theme.Status) (*ui.SVG, ui.Color) {
	if status != theme.StatusNeutral {
		_, fg := p.StatusColors(status)
		// 背景态下用前景色绘制文字/图标，保证在卡面上可读。
		return trendGlyph(trend), fg
	}
	switch trend {
	case TrendUp:
		return lucide.ArrowUp(), p.Success
	case TrendDown:
		return lucide.ArrowDown(), p.Danger
	default:
		return lucide.Minus(), p.MutedForeground
	}
}

// trendGlyph 只取箭头形状，配色由调用方按状态另定，避免图标与颜色两处逻辑分叉。
func trendGlyph(trend StatisticTrend) *ui.SVG {
	switch trend {
	case TrendUp:
		return lucide.ArrowUp()
	case TrendDown:
		return lucide.ArrowDown()
	default:
		return lucide.Minus()
	}
}
