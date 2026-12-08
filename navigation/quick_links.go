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

// QuickLinks is a grid of lifting icon tiles. A tile lifts and deepens its shadow
// on hover: a wireHover signal feeds an animated value read through s.Y/s.Shadow
// bindings, so it stays reactive after the one-pass view.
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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	return root.Children(func() {
		for i, l := range links {
			tile := kit.Press(ui.ButtonBase().Label(l.Label).Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Key(i)
			hot := wireHover(tile)
			k := ui.AnimateTo(func() float32 { return unit(hot.Get()) }, ui.Snappy)
			tile.Style(
				s.Y(func() float32 { return -k.Get() * t.Space(1) }),
				s.Shadow(func() s.BoxShadow {
					d := k.Get()
					return s.BoxShadow{X: 0, Y: 1 + 3*d, Blur: 2 + 6*d, Spread: 0, Color: kit.Shade(0.06 + 0.08*d)}
				}),
			).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
					ui.Icon(icon.Must(l.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
					ui.Text(l.Label).Style(s.SingleLine(true))
				})
			})
			kit.Click(tile, sound.Tap, func() {
				*picked = i
				root.SetChanged()
				kit.Log("QuickLinks", "picked", "index", i)
			})
		}
	})
}
