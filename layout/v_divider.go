package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VDivider is a vertical hairline. Like Divider it does not grow in;
// 原因写在 section.go 的注释里。
func VDivider() ui.Element {
	return ui.Box().Style(s.Height(s.Fill), s.Width(1), s.Background(s.Palette.Border))
}
