package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Navbar is a brand, links and actions; the underline slides. Selection lives in
// a signal mirroring *active, so a ui.Dynamic re-runs the keyed links and the
// underline glides instead of the old per-frame shown/Hovered poll.
func Navbar(brand string, links []string, active *int, actions func()) ui.Element {
	c := ui.Current()
	if brand == "" || len(links) == 0 || active == nil || !valid(*active, len(links)) {
		panic("navigation: Navbar needs a brand, links and an active index")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(6)), s.Padding(t.Space(1), t.Space(4)), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius))
	id := root.ID()
	sel := ptrInt(active)
	return root.Children(func() {
		ui.Text(brand).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.SingleLine(true))
		ui.Row().Style(s.Grow(1), s.Gap(t.Space(1))).FocusGroup(ui.Horizontal).Label(brand).Children(func() {
			ui.Dynamic(func() {
				shown := sel.Get()
				for i, l := range links {
					selected := i == shown
					fg := s.Palette.TextMuted
					if selected {
						fg = s.Palette.Text
					}
					b := kit.Press(ui.ButtonBase().Label(l).Checked(selected).Style(
						s.Padding(t.Space(2), t.Space(2), 0, t.Space(2)),
						s.TextColor(fg),
						s.Hover(s.TextColor(s.Palette.Text)),
						ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
					)).Key(i)
					b.Children(func() {
						ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Stretch)).Children(func() {
							ui.Text(l).Style(s.SingleLine(true))
							line := ui.Box().Style(s.Height(2), s.Radius(999))
							if selected {
								line.Style(s.Background(s.Palette.Accent)).Style(glide(id))
							}
						})
					})
					kit.Click(b, sound.Tap, func() {
						if sel.Peek() != i {
							sel.Set(i)
							kit.Log("Navbar", "picked", "index", i)
						}
					})
				}
			})
		})
		if actions != nil {
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(actions)
		}
	})
}
