package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OptionCard is a radio card with an animated border.
func OptionCard(title, body, value string, selected *string) ui.Element {
	c := ui.Current()
	if selected == nil || title == "" {
		panic("choice: " + who("OptionCard", title) + " needs a title and selection")
	}
	t := c.Theme()
	sel := ptrString(selected)
	root := ui.RadioBase(sel, value).Label(title).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius))
	on := func() bool { return sel.Get() == value }
	rootHot := wireHover(root)
	root.Style(s.Dynamic(func() s.Attr {
		edge, fill := s.Palette.Border, s.Palette.Background
		if on() {
			edge, fill = s.Palette.Accent, s.Palette.Accent.Alpha(0.06)
		} else if rootHot.Get() {
			edge = t.Border.Mix(t.Text, 0.25)
		}
		return s.Of(
			s.Background(ui.AnimateColorTo(func() s.Color { return fill }, ui.Snappy).Get),
			s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return edge }, ui.Snappy).Get),
			s.Align(s.Start),
		)
	}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	root.Children(func() {
		dot(on)
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			if body != "" {
				kit.Muted(body)
			}
		})
	})
	kit.Change(root, sound.Select, func() {
		kit.Log("OptionCard", "selected")
	})
	return root
}