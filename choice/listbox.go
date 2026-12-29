package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Listbox is an inline list choosing one; its highlight slides.
func Listbox(label string, options []string, selected *string) ui.Element {
	c := ui.Current()
	distinct(who("Listbox", label), options)
	if label == "" || selected == nil || !slices.Contains(options, *selected) {
		panic("choice: " + who("Listbox", label) + " needs a label and a valid selection")
	}
	t := ui.Untrack(c.Theme)
	sel := ptrString(selected)
	root := ui.Box().Style(s.Padding(t.Space(1)), s.Radius(t.Radius+2), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	id := root.ID()
	return root.Children(func() {
		group := ui.RadioGroup(func() {
			for _, option := range options {
				opt := option
				row := ui.RadioBase(sel, opt).Label(opt).Style(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Key(opt)
				row.Style(s.Dynamic(func() s.Attr {
					if sel.Get() == opt {
						return s.Of(s.TextColor(s.Palette.Accent))
					}
					return s.Of(s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)))
				}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
				row.Children(func() {
					ui.Show(func() bool { return sel.Get() == opt }, func() {
						ui.Box().Key("highlight").Style(
							s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(t.Radius),
							s.Background(theme.AccentSoft()),
							ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Match: thumbMatch{id}}),
						)
					})
					ui.Text(opt).Style(s.SingleLine(true))
				})
				kit.Change(row, sound.Select, func() {
					root.SetChanged()
					kit.Log("Listbox", "selected", "index", slices.Index(options, sel.Get()))
				})
			}
		})
		group.Label(label).Style(s.Gap(t.Space(0.5)))
	})
}
