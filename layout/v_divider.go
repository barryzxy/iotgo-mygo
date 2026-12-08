package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// VDivider is a vertical hairline growing from center.
)

func VDivider() ui.Element {
	line := ui.Box().Style(s.Height(s.Fill), s.Width(1), s.Background(s.Palette.Border))
	return line.Style(s.ScaleX(1), growScaleY())
}
