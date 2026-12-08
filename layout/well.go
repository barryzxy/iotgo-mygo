package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Well is a sunken box; its content fades in.
func Well(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Padding(theme.InsetCard.Pad()), s.Background(s.Palette.Surface), s.Radius(t.Radius), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 4, Spread: 0, Color: kit.Shade(0.12), Inset: true})).Children(func() {
		kit.Arrive(ui.Column().Style(s.Gap(t.Space(2))), s.Transform{}, 0).Children(content)
	})
}
