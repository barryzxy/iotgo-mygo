package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopoverCard is an arrowed card scaling from its anchor.
func PopoverCard(anchor ui.Element, open *bool, content func()) ui.Element {
	c := ui.Current()
	if open == nil || content == nil {
		panic("overlay: PopoverCard needs open and content")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	openSig := hostOpen(root, open)
	ui.PopoverBase(anchor, openSig, func(panel ui.Element) {
		panel.Style(s.Margin(t.Space(2.5), 0, 0, 0)).Style(s.Origin(0.5, 0))
		kit.Arrive(panel, s.Transform{Scale: 0.9}, 0)
		ui.Column().Style(s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(3))).Style(s.Rotate(45)).Style(s.Margin(0, 0, -t.Space(1.5), 0), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			ui.Column().Style(s.Width(t.Space(72)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Children(content)
		})
	})
	onClosed(openSig, func() { root.SetChanged() })
	moved(openSig, "PopoverCard", func() { sound.Play(sound.Open) }, nil)
	return root
}
