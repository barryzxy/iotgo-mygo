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
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	since := ui.Local(root, "since", func() time.Time { return c.Now() })
	fade := float32(1)
	if left := 3*time.Second - c.Now().Sub(*since); left <= 0 {
		fade = 0
	} else {
		c.After(left)
	}
	root.Style(ui.LiveOpacity(root.AnimateTo("fade", fade, ui.Smooth)))
	return root.Children(func() {
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Accent.Alpha(0.4)))
		ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.SingleLine(true))
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Accent.Alpha(0.4)))
	})
}
