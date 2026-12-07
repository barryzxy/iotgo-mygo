package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickLinks is a grid of lifting icon tiles.
func QuickLinks(label string, links []NavItem, picked *int) ui.Element {
	c := ui.Current()
	if label == "" || len(links) == 0 || picked == nil || *picked < -1 || *picked >= len(links) {
		panic(fmt.Sprintf("navigation: QuickLinks %q needs links and a pick or -1", label))
	}
	for _, l := range links {
		if l.Label == "" {
			panic(fmt.Sprintf("navigation: QuickLinks %q links need labels", label))
		}
		icon.Must(l.Icon)
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	return root.Children(func() {
		for i, l := range links {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tile := kit.Press(ui.ButtonBase().Label(l.Label).Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			k := tile.AnimateTo("lift", unit(tile.Hovered()), ui.Snappy)
			// TODO(mygo 1.0): .Shadow(1 + 3*k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			tile.Translate(0, -k*t.Space(1)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1 + 3*k, Blur: 2 + 6*k, Spread: 0, Color: kit.Shade(0.06 + 0.08*k)})).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
					ui.Icon(icon.Must(l.Icon)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Accent))
					ui.Text(l.Label).Style(s.SingleLine(true))
				})
			})
			if kit.Clicked(tile, sound.Tap) {
				*picked = i
				root.SetChanged()
				kit.Log("QuickLinks", "picked", "index", i)
			}
		}
	})
}
