package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Navbar is a brand, links and actions; the underline slides.
func Navbar(brand string, links []string, active *int, actions func()) ui.Element {
	c := ui.Current()
	if brand == "" || len(links) == 0 || active == nil || !valid(*active, len(links)) {
		panic("navigation: Navbar needs a brand, links and an active index")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(6)), s.Padding(t.Space(1), t.Space(4)), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius))
	id, shown := root.ID(), *active
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(brand).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.SingleLine(true))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Grow(1), s.Gap(t.Space(1))).FocusGroup(ui.Horizontal).Label(brand).Children(func() {
			for i, l := range links {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(l).Checked(i == shown).Style(s.Padding(t.Space(2), t.Space(2), 0, t.Space(2))))
				fg := s.Palette.TextMuted
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if i == shown || b.Hovered() {
					fg = s.Palette.Text
				}
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.TextColor(b.AnimateColor("fg", fg, ui.Snappy)).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Stretch)).Children(func() {
						ui.Text(l).Style(s.SingleLine(true))
						line := ui.Box().Style(s.Height(2), s.Radius(999))
						if i == shown {
							// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							line.Background(s.Palette.Accent).Transition(glide(id))
						}
					})
				})
				if kit.Clicked(b, sound.Tap) && i != *active {
					*active = i
					root.SetChanged()
					kit.Log("Navbar", "picked", "index", i)
				}
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if actions != nil {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(actions)
		}
	})
}
