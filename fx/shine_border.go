package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShineBorder 在内容的边框上添加光泽。
func ShineBorder(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: ShineBorder needs content")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	//// 光泽滑过边界，因此它的停止点是
	//// 移动；它们会在遵循循环的绑定中重建，而不是
	//// 在主体中，只运行一次。
	mid := spin(3 * time.Second)
	none, w := s.Palette.Accent.Alpha(0), float32(0.15)
	inside := func(v float32) float32 { return min(max(v, 0), 1) }
	return root.Children(func() {
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Padding(t.Space(4))).Children(content)
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Radius), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Transparent)).PassThrough(true).Style(s.Dynamic(func() s.Attr {
			m := -0.2 + 1.4*mid.Get()
			return ui.BorderGradient(ui.LinearGradient{Angle: 120, Stops: []ui.GradientStop{at(none, 0), at(none, inside(m-w)),
				at(s.Palette.Accent, inside(m)), at(none, inside(m+w)), at(none, 1)}})
		}))
	})
}
