package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Showcase centers content on a surface stage; content scales in.
func Showcase(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Width(s.Fill), s.Padding(theme.InsetSection.Pad()), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Surface)).
		Children(func() {
			kit.Arrive(ui.Box(), s.Transform{Scale: 0.96}, 0).Children(content)
		})
}
