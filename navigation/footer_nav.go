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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(10)), s.Padding(theme.InsetCard.Pad()), s.Align(s.Start)).Label(label)
	return root.Children(func() {
		for g, grp := range gs {
			col := ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Start)).Key(g)
			kit.Arrive(col, s.Transform{Y: t.Space(2)}, 0).Children(func() {
				ui.Text(grp.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.SingleLine(true))
				for i, l := range grp.Links {
					// Hover tints via s.Hover + a color transition, not a per-frame Hovered() poll.
					b := kit.Press(ui.ButtonBase().Label(l).Style(s.Radius(t.Radius),
						s.TextColor(t.TextMuted),
						s.Hover(s.TextColor(t.Text)),
						ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Key(i)
					b.Children(func() {
						ui.Text(l).Style(s.SingleLine(true))
					})
					kit.Click(b, sound.Tap, func() {
						*picked = [2]int{g, i}
						root.SetChanged()
						kit.Log("FooterNav", "picked", "group", g, "index", i)
					})
				}
			})
		}
	})
}
