package chat

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnreadDivider is a "new messages" line that fades.
func UnreadDivider(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("chat: UnreadDivider needs a label")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	// 三秒后退场：补间值从 1 走到 0，LiveOpacity 直接读它。
	fade := ui.NewAnimated(1, ui.Smooth)
	root.Style(ui.LiveOpacity(fade))
	c.After(3*time.Second, func() { fade.Set(0) })
	return root.Children(func() {
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Accent.Alpha(0.4)))
		ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.SingleLine(true))
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Accent.Alpha(0.4)))
	})
}
