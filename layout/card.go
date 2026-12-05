package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Card is the shared card surface; it lifts on hover.
func Card(c *ui.Context, content func()) ui.Element {
	t := c.Theme()
	return kit.Lift(kit.Card(c).Gap(t.Space(2)).Padding(theme.InsetCard.Pad(c))).Children(content)
}
