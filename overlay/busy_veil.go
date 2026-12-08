package overlay

import (
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BusyVeil covers content with a spinner and message while busy.
func BusyVeil(busy *ui.Signal[bool], message string, content func()) ui.Element {
	c := ui.Current()
	if busy == nil {
		panic("overlay: BusyVeil needs busy")
	}
	if message == "" || content == nil {
		panic("overlay: BusyVeil needs a message and content")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	cover(root, busy, 0, content, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
			Background.Alpha(0.85))).Role(ui.RoleStatus).Label(message).Children(func() {
			feedback.Spinner(message, feedback.SpinnerOptions{})
			ui.Text(message).Style(s.TextColor(s.Palette.TextMuted))
		})
	})
	moved(busy, "BusyVeil", nil, nil)
	return root
}
