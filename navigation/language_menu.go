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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	sig := ptrBool(open)
	sel := ptrInt(chosen)
	root.Children(func() {
		hot := ui.NewSignal(false)
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius),
			s.Background(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(sig.Get()) + (1-unit(sig.Get()))*unit(hot.Get()))
			}),
			ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Expanded(sig)
		trigger.OnHover(hot.Set)
		trigger.Children(func() {
			ui.Icon(icon.Must("globe")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(func() string { return langs[sel.Get()] }).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		})
		popup(trigger, sig, func() {
			ui.Column().Style(s.Width(t.Space(48)), s.Gap(t.Space(0.5))).Children(func() {
				for i, lang := range langs {
					kit.Click(checked(lang, i == sel.Peek(), nil).Key(i), sound.Select, func() {
						sel.Set(i)
						sig.Set(false)
						kit.Log("LanguageMenu", "chose", "index", i)
					})
				}
			})
		})
	})
	return root
}
