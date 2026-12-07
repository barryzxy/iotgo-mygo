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

// AppSwitcher opens a grid of apps from an icon button.
func AppSwitcher(label string, apps []NavItem, picked *int, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || len(apps) == 0 || picked == nil || open == nil || *picked < -1 || *picked >= len(apps) {
		panic(fmt.Sprintf("navigation: AppSwitcher %q needs apps, a pick or -1, and open", label))
	}
	for _, a := range apps {
		if a.Label == "" {
			panic(fmt.Sprintf("navigation: AppSwitcher %q apps need labels", label))
		}
		icon.Must(a.Icon)
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	was, shown := *open, *picked
	root.Children(func() {
		trigger := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Size(t.Space(9), t.Space(9)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Background(trigger.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(*open || trigger.Hovered())), ui.Snappy)).Children(func() {
			ui.Icon(icon.Must("grid-3x3")).Size(theme.IconSizePx, theme.IconSizePx)
		})
		popup(trigger, open, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(t.Space(1))).Children(func() {
				for i, a := range apps {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					// TODO(mygo 1.0): .Width(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					tile := kit.Press(ui.ButtonBase().Label(a.Label).Style(s.Width(t.Space(22)), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(i == shown))
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					bg := s.Palette.SurfaceHover.Alpha(unit(tile.Hovered()))
					if i == shown {
						bg = s.Palette.Accent.Alpha(0.12)
					}
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					tile.Background(tile.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Icon(icon.Must(a.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(a.Label).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
						})
					})
					if kit.Clicked(tile, sound.Select) {
						*picked, *open = i, false
						root.SetChanged()
						kit.Log("AppSwitcher", "picked", "index", i)
					}
				}
			})
		})
	})
	reopened(root, was, *open, "AppSwitcher")
	return root
}
