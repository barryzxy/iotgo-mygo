package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavRail is a narrow rail: icons with labels under them.
func NavRail(label string, list []NavItem, active *int) ui.Element {
	c := ui.Current()
	items("NavRail", label, list, active)
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(20)), s.Gap(t.Space(3)), s.Padding(t.Space(3), 0), s.Align(s.Center)).
		FocusGroup(ui.Vertical).Label(label)
	id, shown := root.ID(), *active
	root.Children(func() {
		for i, it := range list {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			b := kit.Press(ui.ButtonBase().Label(it.Label).Checked(i == shown))
			fg := s.Palette.TextMuted
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if i == shown || b.Hovered() {
				fg = s.Palette.Text
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.TextColor(b.AnimateColor("fg", fg, ui.Snappy)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					stack(i == shown, func() ui.Element {
						// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
						return ui.Box().Style(s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.16))).Transition(glide(id))
					}, func() ui.Element {
						return ui.Box().Size(t.Space(14), t.Space(8)).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Icon(icon.Must(it.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
						})
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(it.Label).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true))
				})
			})
			if kit.Clicked(b, sound.Select) && i != *active {
				*active = i
				root.SetChanged()
				kit.Log("NavRail", "picked", "index", i)
			}
		}
	})
	return root
}
