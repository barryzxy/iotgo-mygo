package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColumnBrowser shows Finder-style folder columns that slide in; cue Select.
func ColumnBrowser(label string, columns [][]string, selected *[]int) ui.Element {
	c := ui.Current()
	if label == "" || len(columns) == 0 || selected == nil || len(*selected) != len(columns) {
		panic(fmt.Sprintf("files: ColumnBrowser %q needs columns and one selection each", label))
	}
	for i, column := range columns {
		seen := map[string]bool{}
		for _, name := range column {
			if name == "" || seen[name] {
				panic(fmt.Sprintf("files: ColumnBrowser %q column %d needs unique names", label, i))
			}
			seen[name] = true
		}
		if s := (*selected)[i]; len(column) == 0 || s < -1 || s >= len(column) {
			panic(fmt.Sprintf("files: ColumnBrowser %q column %d needs items and a selection or -1", label, i))
		}
	}
	t := c.Theme()
	root := kit.Card().Style(style.Width(style.Fill), style.Overflow(style.Clip)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill), style.Height(t.Space(56))).Children(func() {
			for i, column := range columns {
				if i > 0 && (*selected)[i-1] < 0 {
					break
				}
				// Keyed by its folder path: a new one slides in.
				path := make([]string, i)
				for k := range i {
					path[k] = columns[k][(*selected)[k]]
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fmt.Sprintf("%q", path))
				// TODO(mygo 1.0): .Width(t.Space(42)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.ScrollView().Style(style.Width(t.Space(42)), style.Height(style.Fill), style.NoShrink(true), style.Padding(t.Space(1)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 1, 0, 0)).
					FocusGroup(ui.Vertical).Role(ui.RoleList)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(col, style.Transform{X: t.Space(4)}, 0).Children(func() {
					for j, name := range column {
						c.Key(name)
						on := (*selected)[i] == j
						last := i == len(columns)-1
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						row := kit.Press(ui.ButtonBase().Label(name).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(t.Space(1), t.Space(1.5)), style.Radius(t.Radius)).Checked(on))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						row.Background(row.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(row.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						row.TextColor(row.AnimateColor("ink", t.Text.Mix(t.AccentText, unit(on)), ui.Snappy))
						row.Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
								glyph := "folder"
								if last {
									glyph = glyphFor(name)
								}
								ui.Icon(icon.Must(glyph)).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(style.NoShrink(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(name).Style(style.FontSize(t.Rem(0.8)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
								if !last {
									ui.Icon(icon.Must("chevron-right")).Size(12, 12).Style(style.NoShrink(true), style.Opacity(0.6))
								}
							})
						})
						// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
						if row.Clicked() && !on {
							(*selected)[i] = j
							for k := i + 1; k < len(*selected); k++ {
								(*selected)[k] = -1
							}
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("ColumnBrowser", "selected", "column", i, "index", j)
						}
					}
				})
			}
		})
	})
	return root
}

// glyphFor picks a file icon, or a folder without extension.
func glyphFor(name string) string {
	if g := glyph(name); g != "file" {
		return g
	}
	return "folder"
}
