package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DescriptionList fades in key and value rows with dividers.
func DescriptionList(items []KeyValuePair) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius)).Children(func() {
		for i, item := range items {
			row := ui.Column().Key(i).Style(s.Width(s.Fill))
			kit.Arrive(row, s.Transform{}, time.Duration(i)*40*time.Millisecond).Children(func() {
				if i > 0 {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad())).Children(func() {
					kit.Muted(item.Key).Style(s.Width(t.Rem(10)))
					ui.Text(item.Value).Style(s.Grow(1))
				})
			})
		}
	})
}
