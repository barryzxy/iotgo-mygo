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
	t := c.Theme()
	turn := 360 * phase(root, 20*time.Second)
	// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
	return root.Style(ui.GradientFill(ui.LinearGradient{From: t.Accent.Mix(t.Surface, 0.7), To: s.Palette.Surface, Angle: 135 + turn,
		Oklab: true})).Children(content)
}
