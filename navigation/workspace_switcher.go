package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WorkspaceSwitcher picks a workspace from a list with avatars.
func WorkspaceSwitcher(label string, spaces []string, picked *int, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || len(spaces) == 0 || picked == nil || open == nil || !valid(*picked, len(spaces)) {
		panic(fmt.Sprintf("navigation: WorkspaceSwitcher %q needs workspaces, a pick and open", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	sig := ptrBool(open)
	sel := ptrInt(picked)
	avatar := func(name string) { display.Avatar(name, nil).Style(s.Width(t.Space(6)), s.Height(t.Space(6))) }
	root.Children(func() {
		hot := ui.NewSignal(false)
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius),
			s.Background(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(sig.Get()) + (1-unit(sig.Get()))*unit(hot.Get()))
			}),
			ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Expanded(sig)
		trigger.OnHover(hot.Set)
		trigger.Children(func() {
			ui.Dynamic(func() {
				avatar(spaces[sel.Get()])
				ui.Text(func() string { return spaces[sel.Get()] }).Style(s.FontWeight(s.Bold), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
			ui.Icon(icon.Must("chevrons-up-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		})
		popup(trigger, sig, func() {
			ui.Column().Style(s.Width(t.Space(56)), s.Gap(t.Space(0.5))).Children(func() {
				for i, name := range spaces {
					kit.Click(checked(name, i == sel.Peek(), func() { avatar(name) }).Key(i), sound.Select, func() {
						sel.Set(i)
						sig.Set(false)
						kit.Log("WorkspaceSwitcher", "picked", "index", i)
					})
				}
			})
		})
	})
	return root
}
