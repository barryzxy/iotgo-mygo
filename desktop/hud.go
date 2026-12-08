package desktop

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hud shows a level in segments; it fades after changes.
func hud(label, mark string, level float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Column().Style(s.Width(t.Space(48)), s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center), s.Radius(t.Radius*2.5), s.Background(s.Palette.
		SurfaceHover.Alpha(0.94)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.Palette.
		Text.Alpha(0.12)})).Role(ui.RoleStatus).Label(label)
	seen := ui.NewSignal(-1)
	at := ui.NewSignal(time.Time{})
	if level != *seen {
		*seen, *at = level, c.Now()
	}
	left := 1500*time.Millisecond - c.Now().Sub(*at)
	if left > 0 {
		c.After(left)
	}
	root.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return unit(left > 0) }, ui.Smooth).Get()))
	n := int(math.Round(float64(level) * 16))
	return root.Children(func() {
		glyph(mark, 32).Style(s.TextColor(s.Palette.Text)).ContentTransition(ui.ContentTransition{})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			for i := range 16 {
				seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1.5)), s.Radius(999))
				seg.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Text, unit(i < n)) }, ui.Snappy).Get))
			}
		})
	})
}
