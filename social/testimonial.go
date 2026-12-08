package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Testimonial shows a quote, name, and role.
func Testimonial(quote, name, role string) ui.Element {
	c := ui.Current()
	if quote == "" || name == "" || role == "" {
		panic(fmt.Sprintf("social: Testimonial %q needs quote, name and role", name))
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)))
	root.Children(func() {
		mark := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
		kit.Arrive(mark, s.Transform{Scale: 0.5, Rotate: -20}, 0).Children(func() { glyph("quote", 20) })
		ui.Text(quote).Style(s.FontSize(t.Rem(1.02)), s.Width(s.Fill))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(3), 0, 0, 0), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			avatar(User{ID: name, Name: name}, t.Space(10))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				kit.Muted(role).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			})
		})
	})
	return root
}
