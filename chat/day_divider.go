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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.SingleLine(true))
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
	})
}
