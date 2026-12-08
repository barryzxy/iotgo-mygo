package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrSeparator puts a label between two growing lines.
func OrSeparator(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	grow := ui.Keyframes([]ui.Keyframe{
		{Value: 0},
		{At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
		line := func(key string) {
			bar := ui.Box().Key(key).Style(s.Grow(1), s.Basis(0), s.Height(1), s.Background(s.Palette.Border))
			bar.Style(s.ScaleX(func() float32 { return grow.Get() }), s.ScaleY(1))
		}
		line("left")
		kit.Muted(label).Style(s.FontSize(t.Rem(0.85)))
		line("right")
	})
}
