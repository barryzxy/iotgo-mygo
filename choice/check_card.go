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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.CheckboxBase(checked).Label(title).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius))
	on := *checked
	edge, fill := s.Palette.Border, s.Palette.Background
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if on {
		edge, fill = s.Palette.Accent, s.Palette.Accent.Alpha(0.06)
	} else if root.Hovered() {
		edge = t.Border.Mix(t.Text, 0.25)
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return fill }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return edge }, ui.Snappy).Get))
	// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
	root.Style(s.Align(s.Start)).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			if body != "" {
				kit.Muted(body)
			}
		})
		box(root, on, false)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("CheckCard", "toggled", "on", *checked)
	})
	return root
}
