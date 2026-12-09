package chart

import "github.com/egoist/mygo/ui"

// SplineOptions 用于配置 Spline。
type SplineOptions = LineOptions

// Spline 用平滑曲线过各点。
func Spline(label string, labels []string, series []Series, at *int, o SplineOptions) ui.Element {
	return lines(label, labels, series, at, look{smooth: true, h: o.Height, format: o.Format, comp: "Spline"})
}
