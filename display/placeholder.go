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
	t := ui.Untrack(c.Theme)
	hovered := ui.NewSignal(false)
	root := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.TextColor(s.Palette.TextMuted)).OnHover(hovered.Set)
	root.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color {
		if hovered.Get() {
			return s.Palette.Accent
		}
		return s.Palette.Border
	}, ui.Snappy).Get)).Children(func() { kit.Muted(label) })
	return root
}
