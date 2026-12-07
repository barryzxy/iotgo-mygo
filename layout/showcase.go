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
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.Width(s.Fill), s.Padding(theme.InsetSection.Pad()), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Surface)).
		Children(func() {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Box(), s.Transform{Scale: 0.96}, 0).Children(content)
		})
}
