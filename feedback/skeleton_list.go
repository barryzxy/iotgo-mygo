package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// SkeletonList is rows of a sheen avatar and two lines.
)

func SkeletonList(rows int) ui.Element {
	c := ui.Current()
	if rows < 1 {
		panic("feedback: SkeletonList needs a row")
	}
	t := ui.Untrack(c.Theme)
	d := t.Space(10)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleNone)
	return root.Children(func() {
		for i := range rows {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
				sheen(ui.Box().Style(s.Width(d), s.Height(d)).Style(s.NoShrink(true)), d/2)
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(2))).Children(func() {
					sheen(ui.Box().Style(s.Width(s.Percent(40)), s.Height(t.Space(3))), t.Space(1.5))
					sheen(ui.Box().Style(s.Width(s.Percent(80)), s.Height(t.Space(3))), t.Space(1.5))
				})
			}).Key(i)
		}
	})
}
