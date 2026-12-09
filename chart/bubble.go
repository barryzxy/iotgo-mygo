package chart

import "github.com/egoist/mygo/ui"

// BubbleOptions 用于配置 Bubble。
type BubbleOptions = LineOptions

// Bubble 按 Size 摆放圆点。
func Bubble(label string, points []Point, at *int, o BubbleOptions) ui.Element {
	return dots(label, points, at, o, true, "Bubble")
}
