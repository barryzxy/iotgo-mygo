package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconToolbar is groups of icon buttons with tooltips.
func IconToolbar(label string, groups [][]NavItem, used *[2]int) ui.Element {
	c := ui.Current()
	if label == "" || len(groups) == 0 || used == nil {
		panic(fmt.Sprintf("navigation: IconToolbar %q needs groups and a used pointer", label))
	}
	for g, tools := range groups {
		if len(tools) == 0 {
			panic(fmt.Sprintf("navigation: IconToolbar %q group %d is empty", label, g))
		}
		for _, tool := range tools {
			if tool.Label == "" {
				panic(fmt.Sprintf("navigation: IconToolbar %q tools need labels", label))
			}
			icon.Must(tool.Icon)
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Padding(t.Space(1)), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).FocusGroup(ui.Horizontal).Label(label)
	return root.Children(func() {
		for g, tools := range groups {
			if g > 0 {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fmt.Sprint("gap", g))
				// TODO(mygo 1.0): .Height(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(1), s.Height(t.Space(5)), s.Background(s.Palette.Border))
			}
			for i, tool := range tools {
				c.Key(fmt.Sprint(g, "/", i))
				b := kit.Press(ui.ButtonBase().Label(tool.Label).Tooltip(tool.Label).Size(t.Space(8), t.Space(8)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
					ui.Icon(icon.Must(tool.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
				})
				if kit.Clicked(b, sound.Tap) {
					*used = [2]int{g, i}
					root.SetChanged()
					kit.Log("IconToolbar", "used", "group", g, "index", i)
				}
			}
		}
	})
}
