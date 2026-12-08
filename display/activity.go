package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Activity shows actor, action, object and time fading in.
func Activity(actor, action, object, when string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
		ui.Text(actor).Style(s.FontWeight(s.Bold))
		kit.Muted(action)
		ui.Text(object)
		ui.Box().Style(s.Grow(1))
		kit.Muted(when).Style(s.FontSize(t.Rem(0.85)))
	})
	return kit.Arrive(root, s.Transform{}, 0)
}
