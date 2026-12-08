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
	root := ui.Column().Style(s.Width(t.Space(64))).Label(label)
	sigs := make([]*ui.Signal[bool], len(gs))
	for g := range gs {
		sigs[g] = ui.NewSignal(*opened == g)
	}
	return root.Children(func() {
		ui.Accordion(func() {
			for g, grp := range gs {
				sig := sigs[g]
				item := ui.AccordionItem(grp.Title, sig, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Style(kit.Enter).Children(func() {
						for i, l := range grp.Links {
							kit.Click(row(l).Key(i), sound.Tap, func() {
								*picked = [2]int{g, i}
								kit.Log("AccordionNav", "picked", "group", g, "index", i)
							})
						}
					})
				}).Key(g)
				item.OnChange(func() {
					switch {
					case sig.Get():
						*opened = g
					case *opened == g:
						*opened = -1
					}
					sound.Play(sound.Toggle)
					kit.Log("AccordionNav", "toggled", "group", g, "open", sig.Get())
				})
			}
		})
	})
}
