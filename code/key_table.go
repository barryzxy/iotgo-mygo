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
	t := c.Theme()
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("keyboard", label, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(2), t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			for gi, g := range groups {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(g.Name)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(col, style.Transform{Y: t.Space(2)}, time.Duration(gi)*60*time.Millisecond).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(g.Name).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.Padding(0, 0, t.Space(1), 0))
					for si, s := range g.Shortcuts {
						c.Key(si)
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .BorderColor(style.Palette.Border.Alpha(unit(si < len(g.Shortcuts)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1), 0), style.BorderColor(style.Palette.
							Border.Alpha(unit(si < len(g.Shortcuts)-1))), style.BorderWidth(0, 0, 1, 0)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(s.Action).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0))
							// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center), style.NoShrink(true)).Children(func() {
								for ki, k := range strings.Split(s.Keys, "+") {
									c.Key(ki)
									// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									// TODO(mygo 1.0): .MinWidth(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Text(k).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true), style.MinWidth(t.Space(6)), style.TextAlign(style.Center), style.Padding(t.Space(0.5), t.Space(1.5)), style.Background(style.Palette.
										Background), style.BorderColor(style.Palette.
										Border), style.Radius(t.Space(1)), style.BorderWidth(1, 1, 2, 1))
								}
							})
						})
					}
				})
			}
		})
	})
	return root
}
