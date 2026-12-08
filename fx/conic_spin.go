package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConicSpin turns a soft conic gradient behind content.
func ConicSpin(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	cols := palette(t)
	stops := make([]ui.GradientStop, 0, len(cols)+1)
	for i, col := range append(cols, cols[0]) {
		stops = append(stops, at(col.Mix(t.Surface, 0.6), float32(i)/float32(len(cols))))
	}
	turn := spin(10 * time.Second)
	return root.Style(s.Dynamic(func() s.Attr {
		return ui.GradientFill(ui.ConicGradient{Angle: 360 * turn.Get(), Stops: stops, Oklab: true})
	})).Children(content)
}
