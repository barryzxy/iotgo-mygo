package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavItem is a destination's label and Lucide icon.
type NavItem struct{ Label, Icon string }

// items checks a component's items and active index.
func items(component, label string, list []NavItem, active *int) {
	if label == "" || len(list) == 0 || active == nil || !valid(*active, len(list)) {
		panic(fmt.Sprintf("navigation: %s needs a label, items and an active index", component))
	}
	for i, it := range list {
		if it.Label == "" {
			panic(fmt.Sprintf("navigation: %s item %d needs a label", component, i))
		}
		icon.Must(it.Icon)
	}
}

// navList lays out items under a sliding highlight.
func navList(component string, id uint64, list []NavItem, active *int, narrow float32) (picked bool) {
	c := ui.Current()
	t := c.Theme()
	shown := *active
	for i, it := range list {
		b := kit.Press(ui.ButtonBase().Label(it.Label).Style(s.Width(s.Fill), s.Radius(t.Radius)).Checked(i == shown)).Key(i)
		if narrow > 0.5 {
			b.Tooltip(it.Label)
		}
		bg, fg := s.Palette.SurfaceHover.Alpha(0), s.Palette.TextMuted
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case i == shown:
			fg = s.Palette.Accent
		case b.Hovered():
			bg, fg = s.Palette.SurfaceHover, s.Palette.Text
		}
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).Children(func() {
			stack(i == shown, func() ui.Element {
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				return ui.Box().Style(s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Transition(glide(id))
			}, func() ui.Element {
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must(it.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(it.Label).Style(s.SingleLine(true), s.Opacity(1-narrow))
				})
			})
		})
		kit.Click(b, sound.Select, func() {
			if i != *active {
				*active, picked = i, true
				kit.Log(component, "picked", "index", i)
			}
		})
	}
	return picked
}
