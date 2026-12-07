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

// LanguageMenu lists languages with a check on the chosen one.
func LanguageMenu(label string, langs []string, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || len(langs) == 0 || chosen == nil || open == nil || !valid(*chosen, len(langs)) {
		panic(fmt.Sprintf("navigation: LanguageMenu %q needs languages, a choice and open", label))
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	was, shown := *open, *chosen
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(*open || trigger.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("globe")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(langs[*chosen]).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		})
		popup(trigger, open, func() {
			// TODO(mygo 1.0): .Width(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(t.Space(48)), s.Gap(t.Space(0.5))).Children(func() {
				for i, lang := range langs {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					kit.Click(checked(lang, i == shown, nil), sound.Select, func() {
						*chosen, *open = i, false
						root.SetChanged()
						kit.Log("LanguageMenu", "chose", "index", i)
					})
				}
			})
		})
	})
	reopened(root, was, *open, "LanguageMenu")
	return root
}
