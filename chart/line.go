package chart

import (
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Series is a named row of values, one per label.
type Series struct {
	Name   string
	Values []float64
}

// LineOptions 用于配置 line chart。
type LineOptions struct {
	// Height 为图表高度；零则用默认。
	Height float32
	// Format 打印数值；空则用 "%g"。
	Format string
}

// Line draws series as lines over axes.
func Line(label string, labels []string, series []Series, at *int, o LineOptions) ui.Element {
	return lines(label, labels, series, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format, comp: "Line"})
}
