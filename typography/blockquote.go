package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Blockquote is a quote beside a growing accent bar.
func Blockquote(quote string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch)).Children(func() {
		// 强调条从上往下长，是一次性入场相位：挂进只设姿态的小绑定，
		// 途中不重排也不重算样式（ui.LivePose 收 func() s.Transform）。
		grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		ui.Box().Style(s.Width(t.Space(0.5)), s.Height(s.Fill), s.Background(s.Palette.Accent),
			s.Origin(0.5, 0), ui.LivePose(func() s.Transform { return s.Transform{ScaleX: 1, ScaleY: grow.Get()} }))
		ui.Text(quote)
	})
}
