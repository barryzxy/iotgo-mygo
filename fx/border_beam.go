package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BorderBeam 在内容边框周围显示一条光带。
func BorderBeam(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: BorderBeam needs content")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	//// 这里唯一会移动的是光束的角度，因此
	//// 绑定中读取的唯一内容：spin 提供一个运行的循环
	//// 只要此组件这样做，并且 s.Dynamic 遵循它而不重建
	//// 每个帧的子项。
	turn := spin(4 * time.Second)
	none := s.Palette.Accent.Alpha(0)
	stops := []ui.GradientStop{at(none, 0), at(none, 0.8), at(s.Palette.Accent, 0.95), at(none, 1)}
	return root.Children(func() {
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Padding(t.Space(4))).Children(content)
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Radius), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Transparent)).PassThrough(true).Style(s.Dynamic(func() s.Attr {
			return ui.BorderGradient(ui.ConicGradient{Angle: 360 * turn.Get(), Stops: stops})
		}))
	})
}
