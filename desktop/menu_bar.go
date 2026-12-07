package desktop

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is a command with an optional shortcut.
type MenuItem struct{ Label, Shortcut string }

// Menu is a titled list of commands.
type Menu struct {
	Title string
	Items []MenuItem
}

// MenuBar is an app menu bar; opening reports; cue Open.
func MenuBar(app string, menus []Menu, chosen *string) ui.Element {
	c := ui.Current()
	titles, labels := make([]string, len(menus)), []string{}
	for i, m := range menus {
		if len(m.Items) == 0 {
			panic(fmt.Sprintf("desktop: MenuBar menu %q needs items", m.Title))
		}
		for _, it := range m.Items {
			labels = append(labels, it.Label)
		}
		titles[i] = m.Title
	}
	unique("MenuBar", titles)
	// chosen names a command, so labels are unique across menus.
	unique("MenuBar", labels)
	if strings.TrimSpace(app) == "" || chosen == nil {
		panic(fmt.Sprintf("desktop: MenuBar %q needs an app name and a chosen command", app))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Background(s.Palette.
		SurfaceHover), s.BorderColor(s.Palette.
		Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleMenuBar)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	opens := ui.Local(root, "opens", func() map[string]*bool { return map[string]*bool{} })
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(app).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2)), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
		for _, m := range menus {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(strconv.Quote(m.Title))
			open := (*opens)[m.Title]
			if open == nil {
				open = new(bool)
				(*opens)[m.Title] = open
			}
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			trigger := ui.ButtonBase().Label(m.Title).Role(ui.RoleMenuButton).Expanded(*open).Style(s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			trigger.Background(trigger.AnimateColor("bg", s.Palette.Border.Alpha(0.6*max(unit(trigger.Hovered()), unit(*open))), ui.Snappy))
			trigger.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(m.Title).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			})
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			trigger.OnClick(func() {
				*open = !*open
				if *open {
					root.SetChanged()
					sound.Play(sound.Open)
					kit.Log("MenuBar", "opened")
				}
			})
			ui.PopoverBase(trigger, open, func(panel ui.Element) {
				panel.Margin(t.Space(1), 0, 0, 0).MinWidth(t.Space(52)).Padding(t.Space(1)).Gap(t.Space(0.5)).Radius(t.Radius).
					Background(s.Palette.Background).Border(1, s.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0, 0)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
				// TODO(mygo 1.0): .MaxHeight(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
					for _, it := range m.Items {
						c.Key(strconv.Quote(it.Label))
						// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						item := ui.ButtonBase().Label(it.Label).Role(ui.RoleMenuItem).Style(s.Width(s.Fill), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						item.Background(item.AnimateColor("bg", s.Palette.Accent.Alpha(unit(item.Hovered())), ui.Snappy))
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						fg := t.Text.Mix(t.AccentText, unit(item.Hovered()))
						item.Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(it.Label).Style(s.FontSize(t.Rem(0.8)), s.TextColor(fg), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								if it.Shortcut != "" {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									// TODO(mygo 1.0): .TextColor(fg.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Text(it.Shortcut).Style(s.FontSize(t.Rem(0.74)), s.TextColor(fg.Alpha(0.6)), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
								}
							})
						})
						// TODO(mygo 1.0): this handler changes *chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						item.OnClick(func() {
							*open = false
							*chosen = it.Label
							root.SetChanged()
							sound.Play(sound.Tap)
							kit.Log("MenuBar", "chose")
						})
					}
				})
			})
		}
	})
	return root
}
