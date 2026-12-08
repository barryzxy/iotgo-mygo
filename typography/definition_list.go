package typography

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Definition pairs a term with its description.
type Definition struct{ Term, Description string }

// DefinitionList fades term and description rows in.
func DefinitionList(items []Definition) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		for i, item := range items {
			row := ui.Row().Key(i).Style(s.Gap(t.Space(3)))
			kit.Arrive(row, s.Transform{}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Text(item.Term).Style(s.FontWeight(s.Bold), s.Width(t.Rem(10)))
				ui.Text(item.Description).Style(s.Grow(1)).ContentTransition(ui.ContentTransition{})
			})
		}
	})
}
