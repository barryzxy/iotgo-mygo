package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopoverCard is an arrowed card scaling from its anchor.
func PopoverCard(anchor ui.Element, open *bool, content func()) ui.Element {
	c := ui.Current()
	if open == nil || content == nil {
		panic("overlay: PopoverCard needs open and content")
	}
	t := c.Theme()
	root := ui.Box()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(s.Margin(t.Space(2.5), 0, 0, 0)).Style(s.Origin(0.5, 0))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(panel, s.Transform{Scale: 0.9}, 0)
		ui.Column().Style(s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Margin(-t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(3))).Style(s.Rotate(45)).Style(s.Margin(0, 0, -t.Space(1.5), 0), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			// TODO(mygo 1.0): .Width(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(t.Space(72)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Children(content)
		})
	}).Dismissed() {
		root.SetChanged()
	}
	if opened, _ := moved(root, *open, "PopoverCard"); opened {
		sound.Play(sound.Open)
	}
	return root
}
