package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Progress is a bar whose fill eases to the value.
)

func Progress(label string, value func() float64) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: Progress needs a label")
	}
	// value 可能就是「读信号得来的」：在视图体里调一次，它就被记成没有 watcher 的读。
	// 校验交给下面那条动画的 compute，首轮本就跑在响应式里，坏值仍旧第一帧就 panic。
	t := ui.Untrack(c.Theme)
	rad := t.Space(0.75)
	root := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(rad), s.Background(s.Palette.Border), s.Overflow(s.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, value)
	return root.Children(func() {
		fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Radius(rad), s.Background(s.Palette.Accent))
		shown := ui.AnimateTo(func() float32 { return fraction("Progress", value()) }, ui.Smooth)
		fill.Style(s.Width(func() s.Length { return s.Percent(shown.Get() * 100) }))
	})
}
