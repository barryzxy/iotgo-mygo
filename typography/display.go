package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Display 是主视觉大字，入场时向上淡入。
func Display(text string) ui.Element {
	c := ui.Current()
	e := ui.Text(text).Style(s.FontWeight(s.Bold), s.FontSize(ui.Untrack(c.Theme).Rem(3)))
	return kit.Arrive(e, s.Transform{Y: 8}, 0)
}
