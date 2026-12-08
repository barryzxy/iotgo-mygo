package color

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThemePreview draws a small window in th; colors animate.
func ThemePreview(label string, th *ui.Theme) ui.Element {
	c := ui.Current()
	if label == "" || th == nil {
		panic("color: ThemePreview needs a label and a theme")
	}
	t := ui.Untrack(c.Theme)
	// 小窗照 th 画一次：给的是快照，静态底色就够，不必再做动画。
	bar := func(w float32, col s.Color) {
		ui.Box().Style(s.Width(w), s.Height(t.Space(1.5)), s.Radius(999), s.Background(col))
	}
	root := ui.Column().Style(s.Width(t.Space(64)), s.Height(t.Space(40)), s.Radius(t.Radius),
		s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(th.Border), s.Background(th.Background)).
		Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(6)), s.Gap(t.Space(1)), s.Align(s.Center),
			s.Padding(0, t.Space(2), 0, t.Space(2)), s.Background(th.Surface)).Children(func() {
			for _, col := range []s.Color{th.Danger, th.Warning, th.Success} {
				ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2)), s.Radius(999), s.Background(col))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(t.Space(16)), s.Height(s.Fill), s.Gap(t.Space(2)),
				s.Padding(t.Space(2)), s.Background(th.Surface)).Children(func() {
				bar(t.Space(10), th.TextMuted)
				bar(t.Space(8), th.TextMuted)
				bar(t.Space(9), th.Accent)
			})
			ui.Column().Style(s.Grow(1), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
				bar(t.Space(24), th.Text)
				bar(t.Space(36), th.TextMuted)
				bar(t.Space(30), th.TextMuted)
				ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(5)), s.Radius(th.Radius),
					s.Align(s.Center), s.Justify(s.Center), s.Background(th.Accent)).Children(func() {
					bar(t.Space(8), th.AccentText)
				})
			})
		})
	})
}
