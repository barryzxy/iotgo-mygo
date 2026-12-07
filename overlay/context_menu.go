package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextMenu opens a styled menu where target is right-clicked.
func ContextMenu(label string, target ui.Element, list []MenuItem, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	items("ContextMenu", label, list, chosen)
	if open == nil {
		panic("overlay: ContextMenu needs open")
	}
	t := c.Theme()
	root := ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	at := ui.Local(root, "at", func() ui.Point { return ui.Point{} })
	// System menus cannot be styled; this reads the click itself.
	again := target.RightClicked()
	if again {
		x, y, _ := target.PointerPosition()
		*at, *open = ui.Point{X: x, Y: y}, true
		root.SetChanged()
	}
	if target.Shortcut(ui.Shift, ui.KeyF10) {
		*at, *open = ui.Point{Y: target.Bounds().H}, true
		root.SetChanged()
	}
	shown := *chosen
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if *open {
		ui.Overlay(func() {
			// The panel flips off this point to fit.
			// TODO(mygo 1.0): .Left(at.X) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(at.Y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
			point := ui.Box().AttachTo(target, s.AnchorTopLeft, s.AnchorTopLeft).Style(s.Left(at.X), s.Top(at.Y), s.Width(0), s.Height(0))
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
			panel := ui.Box().AttachTo(point, s.AnchorBottomRight, s.AnchorTopLeft).Style(s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).
				Role(ui.RoleMenu).Label(label).Style(s.Origin(0, 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0).Children(func() {
				entries(list, shown, func(i int) {
					*chosen, *open = i, false
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("ContextMenu", "chose", "index", i)
				})
			})
			// TODO(mygo 1.0): PressedOutside() is gone: run the code in .OnPressOutside(func() { … })
			if !again && panel.PressedOutside() || panel.OverlayShortcut(0, ui.KeyEscape) {
				*open = false
				root.SetChanged()
			}
		})
	}
	if opened, _ := moved(root, *open, "ContextMenu"); opened {
		sound.Play(sound.Open)
	}
	return root
}
