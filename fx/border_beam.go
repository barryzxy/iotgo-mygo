package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BorderBeam runs a light segment around content's border.
func BorderBeam(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: BorderBeam needs content")
	}
	t := c.Theme()
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	turn := 360 * phase(root, 4*time.Second)
	none := s.Palette.Accent.Alpha(0)
	return root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Padding(t.Space(4))).Children(content)
		// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): a border's gradient is an attribute in 1.0 (ui.BorderGradient(ui.ConicGradient{…}))
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Radius), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Transparent)).PassThrough(true).
			BorderConicGradient(ui.ConicGradient{Angle: turn, Stops: []ui.GradientStop{at(none, 0), at(none, 0.8),
				at(s.Palette.Accent, 0.95), at(none, 1)}})
	})
}
