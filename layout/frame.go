package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Frame clips content to the theme radius; content fades in.
func Frame(content func()) ui.Element {
	c := ui.Current()
	return ui.Box().Style(s.Overflow(s.Clip), s.Radius(ui.Untrack(c.Theme).Radius)).Children(func() {
		kit.Arrive(ui.Box(), s.Transform{}, 0).Children(content)
	})
}
