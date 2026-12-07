package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavDropdown is a link that opens a panel of sublinks.
func NavDropdown(label string, links []string, picked *int, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || len(links) == 0 || picked == nil || open == nil || *picked < -1 || *picked >= len(links) {
		panic(fmt.Sprintf("navigation: NavDropdown %q needs links, a pick or -1, and open", label))
	}
	t := c.Theme()
	b := ui.Box().Style(s.AlignSelf(s.Start))
	was := *open
	b.Children(func() {
		trigger := opener(label, *open, true)
		toggled(trigger, open)
		ui.Popover(trigger, open, func() {
			// TODO(mygo 1.0): .Width(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(t.Space(44)), s.Gap(t.Space(0.5))).Children(func() {
				for i, l := range links {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					kit.Click(row(l), sound.Tap, func() {
						*picked, *open = i, false
						b.SetChanged()
						kit.Log("NavDropdown", "picked", "index", i)
					})
				}
			})
		})
	})
	reopened(b, was, *open, "NavDropdown")
	return b
}
