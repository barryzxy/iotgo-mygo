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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.
		Accent)).Label(label).Focusable().Tooltip(o.Tooltip)

	// The badge wakes on the pointer and on the keyboard alike, so hover rides a
	// signal while focus is read in the binding, which follows it.
	hovered := ui.NewSignal(false)
	root.OnHover(hovered.Set)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return s.Palette.Accent.Alpha(0).Mix(s.Palette.Accent.Alpha(0.16), unit(hovered.Get() || root.Focused()))
	}, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Scale: 0.4, Rotate: -45}, 0)
	root.Children(func() { glyph("badge-check", 18) })
	return root
}
