package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attention pulses a ring around its content while on.
func Attention(on func() bool, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("feedback: Attention needs content")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		content()
		ui.Show(on, func() {
			ring := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(t.Radius+t.Space(1))).PassThrough(true)
			pulse := ui.Loop(1400*time.Millisecond, ui.EaseOut)
			ring.Style(
				s.BorderWidth(t.Space(0.5)),
				s.BorderColor(func() s.Color { return s.Palette.Accent.Alpha(0.7 * (1 - pulse.Get())) }),
				s.ScaleX(func() float32 { return 1 + 0.08*pulse.Get() }),
				s.ScaleY(func() float32 { return 1 + 0.08*pulse.Get() }),
			)
		})
	})
}
