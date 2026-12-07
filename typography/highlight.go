package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Highlight sweeps a marker behind its text.
func Highlight(text string) ui.Element {
	root := ui.Box().Style(s.AlignSelf(s.Start))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	sweep := root.Keyframes("sweep", []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if sweep > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.35, W: r.W * sweep, H: r.H * 0.65}, s.Palette.Warning.Alpha(0.35), 0)
		}
	})
	return root.Children(func() { ui.Text(text) })
}
