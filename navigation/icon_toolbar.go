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
				ui.Box().Style(s.Width(1), s.Height(t.Space(5)), s.Background(s.Palette.Border)).Key(fmt.Sprint("gap", g))
			}
			for i, tool := range tools {
				// Hover fills via s.Hover + a color transition, not a Hovered() poll.
				b := kit.Press(ui.ButtonBase().Label(tool.Label).Tooltip(tool.Label).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius),
					s.Background(s.Palette.SurfaceHover.Alpha(0)),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Key(fmt.Sprint(g, "/", i))
				b.Children(func() {
					ui.Icon(icon.Must(tool.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				})
				kit.Click(b, sound.Tap, func() {
					*used = [2]int{g, i}
					root.SetChanged()
					kit.Log("IconToolbar", "used", "group", g, "index", i)
				})
			}
		}
	})
}
