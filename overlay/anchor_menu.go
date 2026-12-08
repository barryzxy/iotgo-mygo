package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnchorMenu opens a menu list under a trigger the caller built.
func AnchorMenu(trigger ui.Element, label string, list []MenuItem, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	items("AnchorMenu", label, list, chosen)
	if open == nil {
		panic("overlay: AnchorMenu needs open")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	openSig := hostOpen(root, open)
	mark := hostInt(root, chosen)
	root.Children(func() {
		trigger = trigger.Expanded(openSig)
		trigger.OnClick(func() {
			openSig.Set(!openSig.Get())
			root.SetChanged()
		})
		ui.PopoverBase(trigger, openSig, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			entries(list, mark.Get, func(i int) {
				*chosen = i
				openSig.Set(false)
				sound.Play(sound.Select)
				kit.Log("AnchorMenu", "chose", "index", i)
			})
		})
		onClosed(openSig, func() { root.SetChanged() })
	})
	moved(openSig, "AnchorMenu", func() { sound.Play(sound.Open) }, nil)
	return root
}
