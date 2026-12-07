package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Cluster wraps items aligned Start, Center or End; items glide.
)

func Cluster(align s.Alignment, items []func()) ui.Element {
	c := ui.Current()
	if align != s.Start && align != s.Center && align != s.End {
		panic("layout: Cluster align must be Start, Center or End")
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(align), s.Gap(c.Theme().Space(2))).Children(func() {
		for i, it := range items {
			ui.Box().Key(i).Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true})).Children(it)
		}
	})
}
