package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// AspectBox holds width over height at ratio; it resizes smoothly.
)

func AspectBox(ratio float32, content func()) ui.Element {
	if !finite(ratio) || ratio <= 0 {
		panic("layout: AspectBox ratio must be finite and positive")
	}
	return ui.Box().Style(s.Width(s.Fill), s.AspectRatio(ratio), s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).
		Children(content)
}
