package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpecRow is one specification name and value.
type SpecRow struct {
	Name, Value string
}

// SpecGroup is one specification group; Icon is a Lucide name.
type SpecGroup struct {
	Name, Icon string
	Rows       []SpecRow
}

// Specs shows specification rows under group headings.
func Specs(groups []SpecGroup) ui.Element {
	c := ui.Current()
	if len(groups) == 0 {
		panic("shop: Specs needs groups")
	}
	for _, g := range groups {
		if g.Name == "" || len(g.Rows) == 0 {
			panic(fmt.Sprintf("shop: Specs group %q needs a name and rows", g.Name))
		}
		for _, r := range g.Rows {
			if r.Name == "" || r.Value == "" {
				panic(fmt.Sprintf("shop: Specs group %q row %q needs a name and value", g.Name, r.Name))
			}
		}
	}
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		for i, g := range groups {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(i < len(groups)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			section := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border.Alpha(unit(i < len(groups)-1))), s.BorderWidth(0, 0, 1, 0))
			kit.Stagger(root, section, i).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, 0, t.Space(1.5), 0)).Children(func() {
					if g.Icon != "" {
						ui.Icon(icon.Must(g.Icon)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Accent))
					}
					ui.Text(g.Name).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				})
				for j, r := range g.Rows {
					c.Key(j)
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(1.5), 0), s.Align(s.Start), s.BorderColor(s.Palette.
						Border.Alpha(0.6)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(t.Space(32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(r.Name).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(32)), s.NoShrink(true), s.Wrap(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(r.Value).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					})
				}
			})
		}
	})
	return root
}
