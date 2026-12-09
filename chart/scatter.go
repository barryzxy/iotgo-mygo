package chart

import (
	"github.com/egoist/mygo/ui"
)

// Point 是命名坐标；Size 缩放气泡。
type Point struct {
	Name       string
	X, Y, Size float64
}

// ScatterOptions 用于配置 Scatter。
type ScatterOptions = LineOptions

// Scatter 在双轴上放点。
func Scatter(label string, points []Point, at *int, o ScatterOptions) ui.Element {
	return dots(label, points, at, o, false, "Scatter")
}
