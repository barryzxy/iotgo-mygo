package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccountNav is an avatar opening an account menu.
func AccountNav(name string, image *ui.Bitmap, items []string, picked *int, open *bool) ui.Element {
	c := ui.Current()
	if name == "" || len(items) == 0 || picked == nil || open == nil || *picked < -1 || *picked >= len(items) {
		panic(fmt.Sprintf("navigation: AccountNav %q needs items, a pick or -1, and open", name))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	sig := ptrBool(open)
	sel := ptrInt(picked)
	root.Children(func() {
		trigger := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Radius(999), s.Padding(t.Space(0.5)),
			s.Background(func() s.Color { return s.Palette.Accent.Alpha(0.3 * unit(sig.Get())) }),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Expanded(sig)
		trigger.Children(func() {
			display.Avatar(name, image)
		})
		popup(trigger, sig, func() {
			ui.Column().Style(s.Width(t.Space(52)), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Padding(t.Space(1.5), t.Space(3)))
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				for i, item := range items {
					kit.Click(row(item).Key(i), sound.Tap, func() {
						sel.Set(i)
						sig.Set(false)
						kit.Log("AccountNav", "picked", "index", i)
					})
				}
			})
		})
	})
	return root
}
