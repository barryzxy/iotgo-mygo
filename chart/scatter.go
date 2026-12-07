package chart

import (
	"github.com/egoist/mygo/ui"
)

// Point is a named place; Size scales a bubble.
type Point struct {
	Name       string
	X, Y, Size float64
}

// ScatterOptions tune a Scatter.
type ScatterOptions = LineOptions

// Scatter places points on two axes.
func Scatter(label string, points []Point, at *int, o ScatterOptions) ui.Element {
	return dots(label, points, at, o, false, "Scatter")
}
