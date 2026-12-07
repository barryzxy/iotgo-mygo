package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextMenu opens a styled menu where target is right-clicked.
func ContextMenu(label string, target ui.Element, list []MenuItem, chosen *int, open *bool) ui.Element {
	items("ContextMenu", label, list, chosen)
	if open == nil {
		panic("overlay: ContextMenu needs open")
	}
	t := ui.Current().Theme()
	root := ui.Box()
	openSig := hostOpen(root, open)
	bindOpen(root, open, openSig)
	wireMoved(openSig, "ContextMenu")
	at := ui.NewSignal(ui.Point{})
	skipOutside := ui.NewSignal(false)
	target.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 2 {
			at.Set(ui.Point{X: ev.X, Y: ev.Y})
			skipOutside.Set(true)
			openSig.Set(true)
			root.SetChanged()
		}
	})
	target.OnShortcut(ui.Shift, ui.KeyF10, func() {
		at.Set(ui.Point{Y: target.LayoutBounds().H})
		openSig.Set(true)
		root.SetChanged()
	})
	shown := *chosen
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			// The spot is the press that opened this menu, read once on purpose:
			// a menu already showing does not slide after the pointer.
			ui.AttachTo(target, ui.Placement{Side: ui.SideBottom, Offset: at.Peek().Y}, func(ui.Element) {
				panel := ui.Box().Style(s.Left(at.Peek().X), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)}), s.Origin(0, 0)).Role(ui.RoleMenu).Label(label)
				panel.OnPressOutside(func() {
					if skipOutside.Get() {
						skipOutside.Set(false)
						return
					}
					openSig.Set(false)
					root.SetChanged()
				})
				panel.OnShortcut(0, ui.KeyEscape, func() {
					openSig.Set(false)
					root.SetChanged()
				})
				kit.Arrive(panel, s.Transform{Scale: 0.95}, 0).Children(func() {
					entries(list, shown, func(i int) {
						*chosen = i
						openSig.Set(false)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("ContextMenu", "chose", "index", i)
					})
				})
			})
		})
	})
	return root
}
