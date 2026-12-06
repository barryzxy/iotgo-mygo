package overlay

import (
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// BusyVeil covers content with a spinner and message while busy.
func BusyVeil(c *ui.Context, busy bool, message string, content func()) ui.Element {
	if message == "" || content == nil {
		panic("overlay: BusyVeil needs a message and content")
	}
	t := c.Theme()
	root := ui.Box(c)
	cover(c, root, busy, 0, content, func() {
		ui.Column(c).FillWidth().FillHeight().Center().Gap(t.Space(2)).Padding(theme.InsetCard.Pad(c)).Radius(t.Radius).
			Background(t.Background.Alpha(0.85)).Role(ui.RoleStatus).Label(message).Children(func() {
			feedback.Spinner(c, message, feedback.SpinnerOptions{})
			ui.Text(c, message).TextColor(t.TextMuted)
		})
	})
	moved(root, busy, "BusyVeil")
	return root
}
