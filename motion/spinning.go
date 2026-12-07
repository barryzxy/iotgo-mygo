package motion

import (
	s "github.com/egoist/mygo/style"

	"time"

	"github.com/egoist/mygo/ui"
)

// Spinning turns content continuously.
func Spinning(content func()) ui.Element {
	if content == nil {
		panic("motion: Spinning needs content")
	}
	root := ui.Box()
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
	return root.Style(s.Rotate(root.Loop("crychic.spin", 1600*time.Millisecond, ui.Linear) * 360)).Children(content)
}
