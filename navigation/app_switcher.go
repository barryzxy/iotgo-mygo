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

// AppSwitcher opens a grid of apps from an icon button.
func AppSwitcher(label string, apps []NavItem, picked *int, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || len(apps) == 0 || picked == nil || open == nil || *picked < -1 || *picked >= len(apps) {
		panic(fmt.Sprintf("navigation: AppSwitcher %q needs apps, a pick or -1, and open", label))
	}
	for _, a := range apps {
		if a.Label == "" {
			panic(fmt.Sprintf("navigation: AppSwitcher %q apps need labels", label))
		}
		icon.Must(a.Icon)
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	sig := ptrBool(open)
	sel := ptrInt(picked)
	root.Children(func() {
		hot := ui.NewSignal(false)
		trigger := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(9)), s.Height(t.Space(9)),
			s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius),
			s.Background(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(sig.Get()) + (1-unit(sig.Get()))*unit(hot.Get()))
			}),
			ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Expanded(sig)
		trigger.OnHover(hot.Set)
		trigger.Children(func() {
			ui.Icon(icon.Must("grid-3x3")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
		popup(trigger, sig, func() {
			ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(t.Space(1))).Children(func() {
				for i, a := range apps {
					tile := kit.Press(ui.ButtonBase().Label(a.Label).Style(s.Width(t.Space(22)), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(func() bool { return i == sel.Get() })).Key(i)
					th := wireHover(tile)
					k := ui.AnimateTo(func() float32 { return unit(th.Get()) }, ui.Snappy)
					tile.Style(s.Background(func() s.Color {
						if i == sel.Get() {
							return s.Palette.Accent.Alpha(0.12)
						}
						return s.Palette.SurfaceHover.Alpha(k.Get())
					})).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Icon(icon.Must(a.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
							ui.Text(a.Label).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
						})
					})
					kit.Click(tile, sound.Select, func() {
						sel.Set(i)
						sig.Set(false)
						kit.Log("AppSwitcher", "picked", "index", i)
					})
				}
			})
		})
	})
	return root
}
