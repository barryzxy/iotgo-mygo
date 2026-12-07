package layout

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Collapsible folds content under a title; chevron turns.
func Collapsible(title string, open *bool, content func()) ui.Element {
	c := ui.Current()
	if open == nil {
		panic("layout: Collapsible needs open")
	}
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius), s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: collapseSpring, Size: true}))
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		head := ui.ButtonBase().Style(s.Width(s.Fill), s.Justify(s.Start), s.Gap(t.Space(2)), s.Padding(theme.InsetRow.Pad())).
			Expanded(*open)
		bg := s.Palette.Background
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if head.Hovered() {
			bg = s.Palette.SurfaceHover
		}
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		head.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
			chevron := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			chevron.Style(s.Rotate(ui.AnimateTo(func() float32 { return -90 * unit(!*open) }, ui.Snappy).Get))
			ui.Text(title).Style(s.FontWeight(s.Bold))
		})
		kit.Click(head, sound.Toggle, func() {
			*open = !*open
			root.SetChanged()
			kit.Log("Collapsible", "toggled", "open", *open)
		})
		Collapse(*open, func() {
			ui.Divider()
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2))).Children(content)
		})
	})
}
