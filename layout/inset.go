package layout

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Inset is a recessed surface whose color follows the theme.
func Inset(c *ui.Context, content func()) ui.Element {
	t := c.Theme()
	e := ui.Column(c).Gap(t.Space(2)).Padding(theme.InsetCard.Pad(c)).Radius(t.Radius)
	return e.Background(e.AnimateColor("bg", t.Surface, ui.Smooth)).Children(content)
}
