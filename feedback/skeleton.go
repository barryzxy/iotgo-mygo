package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Skeleton is a placeholder block with a moving sheen.
)

func Skeleton() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return sheen(ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(4))), t.Radius)
}
