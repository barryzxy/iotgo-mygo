package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Watermark tiles faint text over its content.
func Watermark(text string, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Box()
	return root.Children(func() {
		content()
		overlay := ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).PassThrough(true)
		r := overlay.LayoutBounds()
		kit.Settle(root, []float32{r.W, r.H}, func() []float32 {
			b := overlay.LayoutBounds()
			return []float32{b.W, b.H}
		})
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		fade := overlay.Keyframes("fade", []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		overlay.Style(ui.LiveOpacity(fade)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for y := float32(0); y < r.H; y += t.Space(12) {
				for x := float32(0); x < r.W; x += t.Space(18) {
					// TODO(mygo 1.0): .TextColor(s.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					ui.Text(text).Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.TextColor(s.Palette.Text.Alpha(0.06))).Style(s.Rotate(-20)).PassThrough(true)
				}
			}
		})
	})
}
