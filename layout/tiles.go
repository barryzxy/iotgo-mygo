package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tiles lays square tiles in a wrapping grid; tiles lift.
func Tiles(size float32, items []func()) ui.Element {
	c := ui.Current()
	if !finite(size) || size <= 0 {
		panic("layout: Tiles size must be finite and positive")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3))).Children(func() {
		for i, it := range items {
			b := ui.Column().Key(i).Style(s.Width(size), s.Height(size)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			kit.Lift(b).Children(it)
		}
	})
}
