package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccordionNav opens one group of links at once.
func AccordionNav(label string, gs []LinkGroup, picked *[2]int, opened *int) ui.Element {
	c := ui.Current()
	groups("AccordionNav", label, gs, picked)
	if opened == nil || *opened < -1 || *opened >= len(gs) {
		panic(fmt.Sprintf("navigation: AccordionNav %q needs an open group or -1", label))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(64))).Label(label)
	return root.Children(func() {
		ui.Accordion(func() {
			for g, grp := range gs {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(g)
				open := *opened == g
				// TODO(mygo 1.0): ui.AccordionItem takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
				item := ui.AccordionItem(grp.Title, &open, func() {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Transition(kit.Enter).Children(func() {
						for i, l := range grp.Links {
							c.Key(i)
							kit.Click(row(l), sound.Tap, func() {
								*picked = [2]int{g, i}
								root.SetChanged()
								kit.Log("AccordionNav", "picked", "group", g, "index", i)
							})
						}
					})
				})
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				item.OnChange(func() {
					*opened = -1
					if open {
						*opened = g
					}
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("AccordionNav", "toggled", "group", g, "open", open)
				})
			}
		})
	})
}
