package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyPath loops a dot around a rectangle of keyframes.
func KeyPath() ui.Element {
	c := ui.Current()
	t := c.Theme()
	w, h, d := t.Space(40), t.Space(16), t.Space(3)
	ms := time.Millisecond
	xs := []ui.Keyframe{{Value: 0}, {At: 600 * ms, Value: w - d, Ease: ui.EaseInOut}, {At: 1200 * ms, Value: w - d},
		{At: 1800 * ms, Value: 0, Ease: ui.EaseInOut}, {At: 2400 * ms, Value: 0}}
	ys := []ui.Keyframe{{Value: 0}, {At: 600 * ms, Value: 0}, {At: 1200 * ms, Value: h - d, Ease: ui.EaseInOut},
		{At: 1800 * ms, Value: h - d}, {At: 2400 * ms, Value: 0, Ease: ui.EaseInOut}}
	root := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		var track ui.Path
		x0, y0, x1, y1 := r.X+d/2, r.Y+d/2, r.X+r.W-d/2, r.Y+r.H-d/2
		p.StrokePath(track.MoveTo(x0, y0).LineTo(x1, y0).LineTo(x1, y1).LineTo(x0, y1).Close(), 1, s.Palette.Border)
	})
	return root.Children(func() {
		dot := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Radius(999), s.Background(s.Palette.Accent)).Style(s.Width(d), s.Height(d))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		dot.Style(s.Translate(dot.Keyframes("x", xs, forever), dot.Keyframes("y", ys, forever)))
	})
}
