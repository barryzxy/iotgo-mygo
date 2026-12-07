package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// ConicSpin turns a soft conic gradient behind content.
func ConicSpin(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := c.Theme()
	cols := palette(t)
	stops := make([]ui.GradientStop, 0, len(cols)+1)
	for i, col := range append(cols, cols[0]) {
		stops = append(stops, at(col.Mix(t.Surface, 0.6), float32(i)/float32(len(cols))))
	}
	turn := 360 * phase(root, 10*time.Second)
	// TODO(mygo 1.0): .ConicGradient is an attribute now: put s.ConicGradient(…) in the element's Style, given a signal or a function of the state
	return root.Style(ui.GradientFill(ui.ConicGradient{Angle: turn, Stops: stops, Oklab: true})).Children(content)
}
