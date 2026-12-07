package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConicBorder rings content with a turning conic gradient.
func ConicBorder(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: ConicBorder needs content")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(t.Space(4)), s.Radius(t.Radius), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Transparent))
	cols := palette(t)
	stops := make([]ui.GradientStop, 0, len(cols)+1)
	for i, col := range append(cols, cols[0]) {
		stops = append(stops, at(col, float32(i)/float32(len(cols))))
	}
	turn := 360 * phase(root, 6*time.Second)
	// TODO(mygo 1.0): a border's gradient is an attribute in 1.0 (ui.BorderGradient(ui.ConicGradient{…}))
	return root.Style(ui.BorderGradient(ui.ConicGradient{Angle: turn, Stops: stops, Oklab: true})).Children(content)
}
