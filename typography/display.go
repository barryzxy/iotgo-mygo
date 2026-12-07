package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Display is hero text fading up on arrival.
func Display(text string) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .FontSize(c.Theme().Rem(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Text(text).Style(s.FontWeight(s.Bold), s.FontSize(c.Theme().Rem(3)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(e, s.Transform{Y: 8}, 0)
}
