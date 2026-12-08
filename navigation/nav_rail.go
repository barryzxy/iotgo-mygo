package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavRail is a narrow rail: icons with labels under them. Selection lives in a
// signal mirroring *active; a ui.Dynamic re-runs the keyed rows so the marker
// glides and the colours follow, instead of the old per-frame shown/Hovered poll.
func NavRail(label string, list []NavItem, active *int) ui.Element {
	c := ui.Current()
	items("NavRail", label, list, active)
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(t.Space(20)), s.Gap(t.Space(3)), s.Padding(t.Space(3), 0), s.Align(s.Center)).
		FocusGroup(ui.Vertical).Label(label)
	id := root.ID()
	sel := ptrInt(active)
	root.Children(func() {
		ui.Dynamic(func() {
			shown := sel.Get()
			for i, it := range list {
				selected := i == shown
				fg := s.Palette.TextMuted
				if selected {
					fg = s.Palette.Text
				}
				b := kit.Press(ui.ButtonBase().Label(it.Label).Checked(selected).Style(
					s.TextColor(fg),
					s.Hover(s.TextColor(s.Palette.Text)),
					ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
				)).Key(i)
				b.Children(func() {
					ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						stack(selected, func() ui.Element {
							return ui.Box().Style(s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.16))).Style(glide(id))
						}, func() ui.Element {
							return ui.Box().Style(s.Width(t.Space(14)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								ui.Icon(icon.Must(it.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
							})
						})
						ui.Text(it.Label).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true))
					})
				})
				kit.Click(b, sound.Select, func() {
					if sel.Peek() != i {
						sel.Set(i)
						kit.Log("NavRail", "picked", "index", i)
					}
				})
			}
		})
	})
	return root
}
