package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BottomTabs are mobile tabs; the active icon bounces.
func BottomTabs(label string, list []NavItem, active *int) ui.Element {
	c := ui.Current()
	items("BottomTabs", label, list, active)
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Padding(theme.InsetBar.Pad()), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		FocusGroup(ui.Horizontal).Label(label)
	sel := ptrInt(active)
	root.Children(func() {
		for i, it := range list {
			on := func() bool { return i == sel.Get() }
			b := kit.Press(ui.ButtonBase().Label(it.Label).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(1.5), 0)).Checked(on)).Key(i)
			b.Style(s.TextColor(func() s.Color {
				if on() {
					return s.Palette.Accent
				}
				return s.Palette.TextMuted
			}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
					ui.Icon(icon.Must(it.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).
						Style(s.Y(func() float32 { return -t.Space(0.5) * k.Get() }),
							s.ScaleX(func() float32 { return 1 + 0.15*k.Get() }), s.ScaleY(func() float32 { return 1 + 0.15*k.Get() }))
					ui.Text(it.Label).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true))
				})
			})
			kit.Click(b, sound.Select, func() {
				if i != sel.Peek() {
					sel.Set(i)
					kit.Log("BottomTabs", "picked", "index", i)
				}
			})
		}
	})
	return root
}
