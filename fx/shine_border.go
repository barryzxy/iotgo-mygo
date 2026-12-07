package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShineBorder passes a sheen along content's border.
func ShineBorder(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: ShineBorder needs content")
	}
	t := c.Theme()
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	mid := -0.2 + 1.4*phase(root, 3*time.Second)
	none, w := s.Palette.Accent.Alpha(0), float32(0.15)
	inside := func(v float32) float32 { return min(max(v, 0), 1) }
	return root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Padding(t.Space(4))).Children(content)
		// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): a border's gradient is an attribute in 1.0 (ui.BorderGradient(ui.LinearGradient{…}))
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Radius), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Transparent)).PassThrough(true).
			BorderLinearGradient(ui.LinearGradient{Angle: 120, Stops: []ui.GradientStop{at(none, 0), at(none, inside(mid-w)),
				at(s.Palette.Accent, inside(mid)), at(none, inside(mid+w)), at(none, 1)}})
	})
}
