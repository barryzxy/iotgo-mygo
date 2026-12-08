package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Grouped joins rows with separators; row changes spring.
func Grouped(rows []func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Background)).
		Children(func() {
			for i, row := range rows {
				ui.Column().Key(i).Style(s.Width(s.Fill), collapseMotion).Children(func() {
					if i > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
					}
					ui.Column().Style(s.Padding(theme.InsetRow.Pad())).Children(row)
				})
			}
		})
}
