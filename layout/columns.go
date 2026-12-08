package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Columns gives each item an equal column; widths animate.
)

func Columns(items []func()) ui.Element {
	c := ui.Current()
	if len(items) == 0 {
		panic("layout: Columns needs an item")
	}
	return ui.Row().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Start)).Children(func() {
		for i, it := range items {
			ui.Column().Key(i).Style(s.Grow(1), s.Basis(0), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true, Position: true})).
				Children(it)
		}
	})
}
