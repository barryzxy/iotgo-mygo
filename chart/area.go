package chart

import (
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// AreaOptions 用于配置 Area。
type AreaOptions = LineOptions

// Area 在各折线系列下方填充。
func Area(label string, labels []string, series []Series, at *int, o AreaOptions) ui.Element {
	return lines(label, labels, series, at, look{curve: mc.CurveMonotone, fill: true, h: o.Height, format: o.Format, comp: "Area"})
}
