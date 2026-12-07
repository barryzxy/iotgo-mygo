package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Grouped joins rows with separators; row changes spring.
func Grouped(rows []func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Background)).
		Children(func() {
			for i, row := range rows {
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key(i).Style(s.Width(s.Fill)).Transition(collapseMotion).Children(func() {
					if i > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
					}
					// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Padding(theme.InsetRow.Pad())).Children(row)
				})
			}
		})
}
