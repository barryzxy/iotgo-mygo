package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Board scrolls fixed-width columns sideways; columns slide in.
func Board(columns []func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Start), s.Padding(t.Space(1))).Children(func() {
			for i, col := range columns {
				b := ui.Column().Key(i).Style(s.Width(t.Rem(18)), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
					Surface))
				kit.Arrive(b, s.Transform{X: 16}, time.Duration(i)*50*time.Millisecond).Children(col)
			}
		})
	})
}
