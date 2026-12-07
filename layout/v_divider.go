package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// VDivider is a vertical hairline growing from center.
)

func VDivider() ui.Element {
	line := ui.Box().Style(s.Height(s.Fill), s.Width(1), s.Background(s.Palette.Border))
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return line.Style(s.ScaleX(1), s.ScaleY(grow(line)))
}
