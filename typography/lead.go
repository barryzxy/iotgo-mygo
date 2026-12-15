package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lead 是导语，字较大，淡入进场。
func Lead(text string) ui.Element {
	c := ui.Current()
	e := ui.Text(text).Style(s.FontSize(ui.Untrack(c.Theme).Rem(1.25)))
	return kit.Arrive(e, s.Transform{}, 0)
}
