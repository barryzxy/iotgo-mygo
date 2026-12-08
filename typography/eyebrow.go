package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Eyebrow is an accent label sliding in.
func Eyebrow(text string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	e := ui.Text(text).Style(s.TextColor(s.Palette.Accent), s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)))
	return kit.Arrive(e, s.Transform{X: -8}, 0)
}
