package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ruby places a fading annotation over base text.
func Ruby(base, annotation string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		note := kit.Muted(annotation).Style(s.FontSize(t.Rem(0.75)))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(note, s.Transform{}, 0)
		ui.Text(base)
	})
}
