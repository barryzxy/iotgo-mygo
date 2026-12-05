package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Showcase centers content on a surface stage; content scales in.
func Showcase(c *ui.Context, content func()) ui.Element {
	t := c.Theme()
	return ui.Column(c).FillWidth().Padding(theme.InsetSection.Pad(c)).Center().Radius(t.Radius).Background(t.Surface).
		Children(func() { kit.Arrive(ui.Box(c), ui.Pose{Scale: 0.96, Fade: 1}, 0).Children(content) })
}
