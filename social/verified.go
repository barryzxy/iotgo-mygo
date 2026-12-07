package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerifiedOptions are the verification labels.
type VerifiedOptions struct{ Tooltip string }

// Verified shows a check badge with tooltip.
func Verified(label string, o VerifiedOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("social: Verified needs a label")
	}
	def(&o.Tooltip, "Verified account")
	t := c.Theme()
	root := ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.
		Accent)).Label(label).Focusable().Tooltip(o.Tooltip)

	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := unit(root.Hovered() || root.Focused())
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0).Mix(s.Palette.Accent.Alpha(0.16), hover) }, ui.Snappy).Get))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.4, Rotate: -45}, 0)
	root.Children(func() { glyph("badge-check", 18) })
	return root
}
