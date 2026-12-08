package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Breakpoint shows compact under 40 rem, regular under 64.
func Breakpoint(compact, regular, wide func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	sz := c.Size()
	return ui.Box().Style(s.Width(s.Fill)).Children(func() {
		ui.DynamicOn(func() string {
			w := sz.Get().Width
			switch {
			case w < t.Rem(40):
				return "compact"
			case w < t.Rem(64):
				return "regular"
			default:
				return "wide"
			}
		}, func(key string) {
			var fill func()
			switch key {
			case "compact":
				fill = compact
			case "regular":
				fill = regular
			default:
				fill = wide
			}
			slot := ui.Column().Key(key).Style(s.Width(s.Fill), collapseMotion)
			kit.Arrive(slot, s.Transform{}, 0).Children(fill)
		})
	})
}
