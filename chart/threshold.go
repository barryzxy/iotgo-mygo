package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ThresholdOptions 用于配置 Threshold。
type ThresholdOptions struct {
	// Height 为图表高度；零则用默认。
	Height float32
	// Format 打印数值；空则用 "%g"。
	Format string
	// Limit words the limit line; it takes the value.
	Limit string
}

// Threshold 画线；超限点变 danger。
func Threshold(label string, labels []string, vs []float64, limit float64, at *int, o ThresholdOptions) ui.Element {
	c := ui.Current()
	finite("Threshold", label, limit)
	def(&o.Format, "%g")
	def(&o.Limit, "Limit %s")
	t := ui.Untrack(c.Theme)
	return lines(label, labels, []Series{{Name: label, Values: vs}}, at, look{curve: mc.CurveMonotone, h: o.Height,
		format: o.Format, comp: "Threshold", also: []float64{limit},
		over: func(_ ui.Element, y mc.Linear, xs []float32, aims [][]float32, _ *ui.Signal[int]) {
			mc.RuleY(y.At(limit), 1).Style(s.Background(s.Palette.Danger.Alpha(0.6)))
			mc.Anchor(1, y.At(limit), s.End, s.End, func() {
				kit.Muted(fmt.Sprintf(o.Limit, fmt.Sprintf(o.Format, limit))).Style(s.NoWrap(true), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Danger), s.Margin(0, 0, t.Space(0.5), 0))
			})
			for i, v := range vs {
				ink := tone(t, 0)
				if v > limit {
					ink = s.Palette.Danger
				}
				d := mc.Point(xs[i], aims[0][i], t.Space(2.5), t.Space(2.5)).Style(s.Radius(999))
				// 直接涂 ink：这里的目标读数一个信号也没读到，套一层补间只是每帧多
				// 造一个 Animated，值从建好起就是 ink。
				d.Style(s.Background(ink))
			}
		}})
}
