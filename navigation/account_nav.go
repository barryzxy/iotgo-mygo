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
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	was := *open
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Radius(999), s.Padding(t.Space(0.5)))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.3 * unit(*open || trigger.Hovered())) }, ui.Snappy).Get)).Children(func() {
			display.Avatar(name, image)
		})
		popup(trigger, open, func() {
			// TODO(mygo 1.0): .Width(t.Space(52)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(t.Space(52)), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Padding(t.Space(1.5), t.Space(3)))
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				for i, item := range items {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					kit.Click(row(item), sound.Tap, func() {
						*picked, *open = i, false
						root.SetChanged()
						kit.Log("AccountNav", "picked", "index", i)
					})
				}
			})
		})
	})
	reopened(root, was, *open, "AccountNav")
	return root
}
