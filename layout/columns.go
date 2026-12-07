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
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(4)), s.Align(s.Start)).Children(func() {
		for i, it := range items {
			ui.Column().Key(i).Style(s.Grow(1), s.Basis(0), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true, Position: true})).
				Children(it)
		}
	})
}
