package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Presence scales and fades content in and out.
func Presence(shown *ui.Signal[bool], content func()) ui.Element {
	c := ui.Current()
	if shown == nil || content == nil {
		panic("motion: Presence needs a shown signal and content")
	}
	t := ui.Untrack(c.Theme)
	pop := s.Of(
		s.Enter(s.Scale(0.95), s.Y(t.Space(2)), s.Opacity(0)),
		s.Exit(s.Scale(0.95), s.Y(t.Space(2)), s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Opacity: true}),
	)
	return ui.Box().Children(func() {
		ui.Show(shown.Get, func() {
			ui.Box().Style(pop).Children(content)
		})
	})
}
