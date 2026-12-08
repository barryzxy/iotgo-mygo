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
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		box := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		box.Style(s.Background(ui.AnimateColorTo(func() s.Color { return color }, ui.Snappy).Get))
		kit.Muted(label).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)))
	})
}
