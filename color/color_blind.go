package color

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorBlindOptions tune a ColorBlind.
type ColorBlindOptions struct {
	// Names title the normal, protan, deutan and tritan rows.
	Names [4]string
}

// ColorBlind shows colors as color-blind eyes see them.
func ColorBlind(colors []s.Color, o ColorBlindOptions) ui.Element {
	c := ui.Current()
	if len(colors) == 0 {
		panic("color: ColorBlind needs colors")
	}
	if o.Names == ([4]string{}) {
		o.Names = [4]string{"Normal", "Protan", "Deutan", "Tritan"}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5))).Children(func() {
		for k, name := range o.Names {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(k)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleGroup).Label(name)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{X: -t.Space(2)}, time.Duration(k)*60*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(name).Style(s.Width(t.Space(18)))
				for i, col := range colors {
					if k > 0 {
						col = seen(col, k-1)
					}
					c.Key(i)
					swatch(col, t.Space(8), t.Space(8))
				}
			})
		}
	})
}
