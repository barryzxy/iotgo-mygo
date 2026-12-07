package chart

import "github.com/egoist/mygo/ui"

// BubbleOptions tune a Bubble.
type BubbleOptions = LineOptions

// Bubble places points sized by Size.
func Bubble(label string, points []Point, at *int, o BubbleOptions) ui.Element {
	return dots(label, points, at, o, true, "Bubble")
}
