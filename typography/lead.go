package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lead is large introductory text fading in.
func Lead(text string) ui.Element {
	c := ui.Current()
	e := ui.Text(text).Style(s.FontSize(ui.Untrack(c.Theme).Rem(1.25)))
	return kit.Arrive(e, s.Transform{}, 0)
}
