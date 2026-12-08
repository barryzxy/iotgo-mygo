package code

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shortcut is one keyboard shortcut, keys joined by "+".
type Shortcut struct {
	Keys, Action string
}

// KeyGroup is a named group of shortcuts.
type KeyGroup struct {
	Name      string
	Shortcuts []Shortcut
}

// KeyTable lists keyboard shortcuts as key caps by group.
func KeyTable(label string, groups []KeyGroup) ui.Element {
	c := ui.Current()
	if label == "" || len(groups) == 0 {
		panic(fmt.Sprintf("code: KeyTable %q needs a label and groups", label))
	}
	seen := map[string]bool{}
	for _, g := range groups {
		if g.Name == "" || seen[g.Name] || len(g.Shortcuts) == 0 {
			panic(fmt.Sprintf("code: KeyTable %q needs a unique name and shortcuts in every group", label))
		}
		seen[g.Name] = true
		for _, s := range g.Shortcuts {
			if s.Keys == "" || s.Action == "" || strings.Contains("+"+s.Keys+"+", "++") {
				panic(fmt.Sprintf("code: KeyTable %q needs keys and an action in every shortcut", label))
			}
		}
	}
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("keyboard", label, nil)
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(2), t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			for gi, g := range groups {
				col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5))).Key(g.Name)
				kit.Arrive(col, style.Transform{Y: t.Space(2)}, time.Duration(gi)*60*time.Millisecond).Children(func() {
					kit.Muted(g.Name).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.Padding(0, 0, t.Space(1), 0))
					for si, s := range g.Shortcuts {
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1), 0), style.BorderColor(style.Palette.
							Border.Alpha(unit(si < len(g.Shortcuts)-1))), style.BorderWidth(0, 0, 1, 0)).Children(func() {
							ui.Text(s.Action).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0))
							ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center), style.NoShrink(true)).Children(func() {
								for ki, k := range strings.Split(s.Keys, "+") {
									ui.Text(k).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true), style.MinWidth(t.Space(6)), style.TextAlign(style.Center), style.Padding(t.Space(0.5), t.Space(1.5)), style.Background(style.Palette.
										Background), style.BorderColor(style.Palette.
										Border), style.Radius(t.Space(1)), style.BorderWidth(1, 1, 2, 1)).Key(ki)
								}
							})
						}).Key(si)
					}
				})
			}
		})
	})
	return root
}
