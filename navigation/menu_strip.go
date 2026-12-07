package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuStrip is a bar of titles opening links.
func MenuStrip(label string, menus []LinkGroup, picked *[2]int, opened *int) ui.Element {
	c := ui.Current()
	groups("MenuStrip", label, menus, picked)
	if opened == nil || *opened < -1 || *opened >= len(menus) {
		panic(fmt.Sprintf("navigation: MenuStrip %q needs an open menu or -1", label))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface)).
		FocusGroup(ui.Horizontal).Label(label)
	was := *opened
	root.Children(func() {
		for g, m := range menus {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(g)
			open := *opened == g
			trigger := opener(m.Title, open, false)
			toggled(trigger, &open)
			// TODO(mygo 1.0): ui.Popover takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
			ui.Popover(trigger, &open, func() {
				// TODO(mygo 1.0): .Width(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(t.Space(44)), s.Gap(t.Space(0.5))).Children(func() {
					for i, l := range m.Links {
						c.Key(i)
						kit.Click(row(l), sound.Tap, func() {
							*picked, open = [2]int{g, i}, false
							root.SetChanged()
							kit.Log("MenuStrip", "picked", "menu", g, "index", i)
						})
					}
				})
			})
			switch {
			case open:
				*opened = g
			case *opened == g:
				*opened = -1
			}
		}
	})
	reopened(root, was, *opened, "MenuStrip")
	return root
}
