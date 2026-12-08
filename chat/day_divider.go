package chat

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DayDivider is a day label between two lines; fades in.
func DayDivider(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("chat: DayDivider needs a label")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
		kit.Muted(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.SingleLine(true))
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
	})
}
