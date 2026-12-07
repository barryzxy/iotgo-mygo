package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Placeholder is a dashed box whose dash color animates.
func Placeholder(label string, w, h float32) ui.Element {
	c := ui.Current()
	if !finite(float64(w)) || !finite(float64(h)) || w <= 0 || h <= 0 {
		panic("display: Placeholder size must be finite and positive")
	}
	t := c.Theme()
	root := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.TextColor(s.Palette.TextMuted))
	border := s.Palette.Border
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if root.Hovered() {
		border = s.Palette.Accent
	}
	// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return border }, ui.Snappy).Get)).Children(func() { kit.Muted(label) })
	return root
}
