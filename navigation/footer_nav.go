package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FooterNav is columns of links under titles.
func FooterNav(label string, gs []LinkGroup, picked *[2]int) ui.Element {
	c := ui.Current()
	groups("FooterNav", label, gs, picked)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(10)), s.Padding(theme.InsetCard.Pad()), s.Align(s.Start)).Label(label)
	return root.Children(func() {
		for g, grp := range gs {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(g)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			col := ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Start))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(col, s.Transform{Y: t.Space(2)}, 0).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(grp.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.SingleLine(true))
				for i, l := range grp.Links {
					c.Key(i)
					b := kit.Press(ui.ButtonBase().Label(l).Style(s.Radius(t.Radius)))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.TextColor(b.AnimateColor("fg", t.TextMuted.Mix(t.Text, unit(b.Hovered())), ui.Snappy)).Children(func() {
						ui.Text(l).Style(s.SingleLine(true))
					})
					if kit.Clicked(b, sound.Tap) {
						*picked = [2]int{g, i}
						root.SetChanged()
						kit.Log("FooterNav", "picked", "group", g, "index", i)
					}
				}
			})
		}
	})
}
