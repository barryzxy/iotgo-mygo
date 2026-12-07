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
		note := kit.Muted(annotation).FontSize(t.Rem(0.75))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(note, s.Transform{}, 0)
		ui.Text(base)
	})
}
