package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Truncate 是one ellipsized line with a tooltip。
func Truncate(text string) ui.Element {
	return ui.Text(text).Style(s.SingleLine(true)).Tooltip(text).ContentTransition(ui.ContentTransition{})
}
