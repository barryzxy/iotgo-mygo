package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// SkeletonText is n sheen lines, the last one shorter.
)

func SkeletonText(lines int) ui.Element {
	c := ui.Current()
	if lines < 1 {
		panic("feedback: SkeletonText needs a line")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleNone)
	return root.Children(func() {
		for i := range lines {
			line := ui.Box().Style(s.Height(t.Space(3)), s.Width(s.Percent(100))).Key(i)
			if i == lines-1 && lines > 1 {
				line.Style(s.Width(s.Percent(60)))
			}
			sheen(line, t.Space(1.5))
		}
	})
}
