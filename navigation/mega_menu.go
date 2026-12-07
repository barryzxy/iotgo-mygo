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
	t := c.Theme()
	b := ui.Box().Style(s.AlignSelf(s.Start))
	was := *open
	b.Children(func() {
		trigger := opener(label, *open, false)
		toggled(trigger, open)
		ui.Popover(trigger, open, func() {
			// TODO(mygo 1.0): .Gap(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			panel := ui.Row().Style(s.Gap(t.Space(8)), s.Padding(t.Space(2)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.96}, 0).Children(func() {
				for g, grp := range gs {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(g)
					// TODO(mygo 1.0): .Width(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(t.Space(40)), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(grp.Title).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(3)))
						for i, l := range grp.Links {
							c.Key(i)
							if kit.Clicked(row(l), sound.Tap) {
								*picked, *open = [2]int{g, i}, false
								b.SetChanged()
								kit.Log("MegaMenu", "picked", "group", g, "index", i)
							}
						}
					})
				}
			})
		})
	})
	reopened(b, was, *open, "MegaMenu")
	return b
}
