package color

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaletteOptions tune a Palette.
type PaletteOptions struct {
	// Steps counts shades from light to dark; 9 when zero.
	Steps int
}

// Palette shows shades of base's hue; they grow in.
func Palette(base s.Color, o PaletteOptions) ui.Element {
	c := ui.Current()
	if o.Steps == 0 {
		o.Steps = 9
	}
	if o.Steps < 2 || o.Steps > 20 {
		panic(fmt.Sprintf("color: Palette needs 2 to 20 steps, not %d", o.Steps))
	}
	t := c.Theme()
	_, ch, h := oklch(base)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))).Role(ui.RoleList).Label(hexOf(base)).Children(func() {
		for i := range o.Steps {
			l := 0.95 - 0.7*float64(i)/float64(o.Steps-1)
			shade := s.Oklch(float32(l), float32(ch), float32(h)).SRGB()
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(swatch(shade, t.Space(9), t.Space(12)), s.Transform{Scale: 0.6}, time.Duration(i)*40*time.Millisecond)
		}
	})
}
