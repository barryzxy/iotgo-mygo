package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckCard is a selectable card with animated border and check.
func CheckCard(title, body string, checked *bool) ui.Element {
	c := ui.Current()
	if checked == nil || title == "" {
		panic("choice: " + who("CheckCard", title) + " needs a title and state")
	}
	t := c.Theme()
	state := ptrBool(checked)
	root := ui.CheckboxBase(state).Label(title).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius))
	root.Style(s.Dynamic(func() s.Attr {
		edge, fill := s.Palette.Border, s.Palette.Background
		if state.Get() {
			edge, fill = s.Palette.Accent, s.Palette.Accent.Alpha(0.06)
		}
		return s.Of(s.Background(fill), s.BorderWidth(1), s.BorderColor(edge))
	}), s.Hover(s.BorderColor(t.Border.Mix(t.Text, 0.25))), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	root.Style(s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			if body != "" {
				kit.Muted(body)
			}
		})
		box(state.Get, func() bool { return false })
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("CheckCard", "toggled", "on", state.Get())
	})
	return root
}
