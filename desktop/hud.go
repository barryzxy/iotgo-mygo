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
	// TODO(mygo 1.0): .Width(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.94)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Shadow(s.Palette.Text.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(48)), s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center), s.Radius(t.Radius*2.5), s.Background(s.Palette.
		SurfaceHover.Alpha(0.94)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.Palette.
		Text.Alpha(0.12)})).Role(ui.RoleStatus).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	seen := ui.Local(root, "seen", func() float32 { return -1 })
	at := ui.Local(root, "at", func() time.Time { return time.Time{} })
	if level != *seen {
		*seen, *at = level, c.Now()
	}
	left := 1500*time.Millisecond - c.Now().Sub(*at)
	if left > 0 {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(left)
	}
	// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	root.Style(ui.LiveOpacity(root.AnimateTo("shown", unit(left > 0), ui.Smooth)))
	n := int(math.Round(float64(level) * 16))
	return root.Children(func() {
		glyph(mark, 32).Style(s.TextColor(s.Palette.Text)).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			for i := range 16 {
				// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1.5)), s.Radius(999))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				seg.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Text, unit(i < n)) }, ui.Snappy).Get))
			}
		})
	})
}
