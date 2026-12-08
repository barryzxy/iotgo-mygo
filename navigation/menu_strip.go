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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface)).
		FocusGroup(ui.Horizontal).Label(label)
	// One open-signal per menu so ui.Popover can drive each; a trigger click
	// opens one and closes the rest, mirroring *opened for the host.
	sigs := make([]*ui.Signal[bool], len(menus))
	for g := range menus {
		sigs[g] = ui.NewSignal(*opened == g)
	}
	openOne := func(g int, on bool) {
		for j := range sigs {
			sigs[j].Set(j == g && on)
		}
		if on {
			sound.Play(sound.Open)
			*opened = g
		} else {
			*opened = -1
		}
	}
	root.Children(func() {
		for g, m := range menus {
			sig := sigs[g]
			trigger := opener(m.Title, sig, false).Key(g)
			trigger.OnClick(func() { openOne(g, !sig.Peek()) })
			ui.Popover(trigger, sig, func(panel ui.Element) {
				kit.Arrive(ui.Column().Style(s.Width(t.Space(44)), s.Gap(t.Space(0.5)), s.Padding(t.Space(1))), s.Transform{Scale: 0.96}, 0).Children(func() {
					for i, l := range m.Links {
						kit.Click(row(l).Key(i), sound.Tap, func() {
							*picked = [2]int{g, i}
							openOne(g, false)
							kit.Log("MenuStrip", "picked", "menu", g, "index", i)
						})
					}
				})
			})
		}
	})
	return root
}
