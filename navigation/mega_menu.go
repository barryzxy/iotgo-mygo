package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkGroup is a titled group of links.
type LinkGroup struct {
	Title string
	Links []string
}

// groups checks link groups and a picked group and link.
func groups(component, label string, gs []LinkGroup, picked *[2]int) {
	if label == "" || len(gs) == 0 || picked == nil {
		panic(fmt.Sprintf("navigation: %s needs a label, groups and a pick", component))
	}
	for g, grp := range gs {
		if grp.Title == "" || len(grp.Links) == 0 {
			panic(fmt.Sprintf("navigation: %s group %d needs a title and links", component, g))
		}
	}
	if *picked != [2]int{-1, -1} && (!valid(picked[0], len(gs)) || !valid(picked[1], len(gs[picked[0]].Links))) {
		panic(fmt.Sprintf("navigation: %s pick %v is no link", component, *picked))
	}
}

// MegaMenu opens a wide panel of grouped links.
func MegaMenu(label string, gs []LinkGroup, picked *[2]int, open *bool) ui.Element {
	c := ui.Current()
	groups("MegaMenu", label, gs, picked)
	if open == nil {
		panic(fmt.Sprintf("navigation: MegaMenu %q needs open", label))
	}
	t := ui.Untrack(c.Theme)
	b := ui.Box().Style(s.AlignSelf(s.Start))
	sig := ptrBool(open)
	b.Children(func() {
		trigger := opener(label, sig, false)
		toggled(trigger, sig)
		ui.Popover(trigger, sig, func(panel ui.Element) {
			wide := ui.Row().Style(s.Gap(t.Space(8)), s.Padding(t.Space(2)))
			kit.Arrive(wide, s.Transform{Scale: 0.96}, 0).Children(func() {
				for g, grp := range gs {
					ui.Column().Style(s.Width(t.Space(40)), s.Gap(t.Space(0.5))).Children(func() {
						kit.Muted(grp.Title).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(3)))
						for i, l := range grp.Links {
							kit.Click(row(l).Key(i), sound.Tap, func() {
								*picked = [2]int{g, i}
								sig.Set(false)
								kit.Log("MegaMenu", "picked", "group", g, "index", i)
							})
						}
					}).Key(g)
				}
			})
		})
	})
	return b
}
