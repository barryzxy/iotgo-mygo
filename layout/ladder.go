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
			kit.Arrive(r, style.Transform{Y: 8}, time.Duration(i)*60*time.Millisecond).Children(func() {
				side := func(key string, fill bool) {
					col := ui.Column().Key(key).Style(style.Grow(1), style.Basis(0), style.Padding(theme.InsetRow.Pad()))
					if key == "start" {
						col.Style(style.Align(style.End))
					}
					if fill {
						col.Children(row)
					}
				}
				side("start", i%2 == 0)
				ui.Box().Style(style.Width(1), style.Background(style.Palette.Border))
				side("end", i%2 == 1)
			})
		}
	})
}
