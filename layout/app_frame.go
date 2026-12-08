package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AppFrame stacks top bar, content, status bar; bars slide.
func AppFrame(top, content, status func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		bar := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center))
		kit.ArriveFade(bar, s.Transform{Y: -8}, 1, 0).Children(top)
		ui.Divider()
		ui.Column().Style(s.Grow(1)).Children(content)
		ui.Divider()
		foot := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center))
		kit.ArriveFade(foot, s.Transform{Y: 8}, 1, 80*time.Millisecond).Children(status)
	})
}
