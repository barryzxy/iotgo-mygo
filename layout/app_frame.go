package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// AppFrame stacks top bar, content, status bar; bars slide.
func AppFrame(c *ui.Context, top, content, status func()) ui.Element {
	t := c.Theme()
	return ui.Column(c).Fill().Children(func() {
		bar := ui.Row(c).FillWidth().Gap(t.Space(3)).Padding(theme.InsetBar.Pad(c)).AlignItems(ui.Center)
		kit.Arrive(bar, ui.Pose{Y: -8, Fade: 1}, 0).Children(top)
		ui.Divider(c)
		ui.Column(c).Grow(1).Children(content)
		ui.Divider(c)
		foot := ui.Row(c).FillWidth().Gap(t.Space(3)).Padding(theme.InsetBar.Pad(c)).AlignItems(ui.Center)
		kit.Arrive(foot, ui.Pose{Y: 8, Fade: 1}, 80*time.Millisecond).Children(status)
	})
}
