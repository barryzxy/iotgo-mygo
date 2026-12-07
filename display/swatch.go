package display

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Swatch is a color sample with its hex value.
func Swatch(color s.Color) ui.Element {
	c := ui.Current()
	if color.A == 0 {
		panic("display: Swatch needs a color")
	}
	label := fmt.Sprintf("#%02X%02X%02X", color.R, color.G, color.B)
	if color.A != 255 {
		label = fmt.Sprintf("#%02X%02X%02X%02X", color.R, color.G, color.B, color.A)
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		box := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		box.Style(s.Background(ui.AnimateColorTo(func() s.Color { return color }, ui.Snappy).Get))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(label).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)))
	})
}
