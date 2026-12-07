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
	shown := *active
	root.Children(func() {
		for i, it := range list {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(it.Label).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(1.5), 0)).Checked(i == shown))
			fg := s.Palette.TextMuted
			if i == shown {
				fg = s.Palette.Accent
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.TextColor(b.AnimateColor("fg", fg, ui.Snappy)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					ic := ui.Icon(icon.Must(it.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					k := ic.AnimateTo("lift", unit(i == shown), ui.Bouncy)
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					ic.Translate(0, -t.Space(0.5)*k).Scale(1+0.15*k, 1+0.15*k)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(it.Label).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true))
				})
			})
			if kit.Clicked(b, sound.Select) && i != *active {
				*active = i
				root.SetChanged()
				kit.Log("BottomTabs", "picked", "index", i)
			}
		}
	})
	return root
}
