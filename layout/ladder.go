package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ladder alternates rows around a center line; rows rise.
func Ladder(rows []func()) ui.Element {
	return ui.Column().Style(style.Width(style.Fill)).Children(func() {
		for i, row := range rows {
			r := ui.Row().Key(i).Style(style.Width(style.Fill), style.Align(style.Stretch))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(r, style.Transform{Y: 8}, time.Duration(i)*60*time.Millisecond).Children(func() {
				side := func(key string, fill bool) {
					// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					s := ui.Column().Key(key).Style(style.Grow(1), style.Basis(0), style.Padding(theme.InsetRow.Pad()))
					if key == "start" {
						// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
						s.AlignItems(style.End)
					}
					if fill {
						s.Children(row)
					}
				}
				side("start", i%2 == 0)
				ui.Box().Style(style.Width(1), style.Background(style.Palette.Border))
				side("end", i%2 == 1)
			})
		}
	})
}
