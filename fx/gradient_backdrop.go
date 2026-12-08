package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GradientBackdrop fills behind content from accent to surface, turning slowly.
func GradientBackdrop(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	turn := spin(20 * time.Second)
	return root.Style(s.Dynamic(func() s.Attr {
		return ui.GradientFill(ui.LinearGradient{From: t.Accent.Mix(t.Surface, 0.7), To: s.Palette.Surface, Angle: 135 + 360*turn.Get(),
			Oklab: true})
	})).Children(content)
}
