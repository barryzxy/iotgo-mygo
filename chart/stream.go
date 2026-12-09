package chart

import (
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StreamOptions 用于配置 Stream。
type StreamOptions = LineOptions

// Stream 沿中线堆叠面积。
func Stream(label string, labels []string, series []Series, at *int, o StreamOptions) ui.Element {
	return lines(label, labels, series, at, look{curve: mc.CurveMonotone, fill: true, stack: true, center: true,
		h: o.Height, format: o.Format, comp: "Stream"})
}
