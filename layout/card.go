package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card is the shared card surface; it lifts on hover.
func Card(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return kit.Lift(kit.Card().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))).Children(content)
}
