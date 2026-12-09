package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConicBorder 用旋转的锥形渐变环绕内容。
func ConicBorder(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: ConicBorder needs content")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(t.Space(4)), s.Radius(t.Radius), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Transparent))
	cols := palette(t)
	stops := make([]ui.GradientStop, 0, len(cols)+1)
	for i, col := range append(cols, cols[0]) {
		stops = append(stops, at(col, float32(i)/float32(len(cols))))
	}
	turn := spin(6 * time.Second)
	return root.Style(s.Dynamic(func() s.Attr {
		return ui.BorderGradient(ui.ConicGradient{Angle: 360 * turn.Get(), Stops: stops, Oklab: true})
	})).Children(content)
}
