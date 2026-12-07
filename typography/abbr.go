package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Abbr is dotted text with a full-term tooltip.
func Abbr(abbr, full string) ui.Element {
	root := ui.Box().Style(s.AlignSelf(s.Start)).Tooltip(full)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	p := root.Keyframes("dots", []ui.Keyframe{{Value: 0}, {At: 160 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root.DrawOver(func(painter *ui.Painter, r ui.Rect) {
		for x := r.X; x < r.X+r.W; x += 3 {
			painter.Fill(ui.Rect{X: x, Y: r.Y + r.H - 1, W: 1, H: 1}, s.Palette.TextMuted.Alpha(p), 0.5)
		}
	})
	return root.Children(func() { ui.Text(abbr) })
}
