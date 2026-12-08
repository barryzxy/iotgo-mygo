package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Display is hero text fading up on arrival.
func Display(text string) ui.Element {
	c := ui.Current()
	e := ui.Text(text).Style(s.FontWeight(s.Bold), s.FontSize(ui.Untrack(c.Theme).Rem(3)))
	return kit.Arrive(e, s.Transform{Y: 8}, 0)
}
