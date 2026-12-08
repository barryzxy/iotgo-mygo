package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Hint is muted help text with an info icon.
func Hint(text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("feedback: Hint needs text")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Start), s.TextColor(s.Palette.TextMuted))
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		ui.Icon(icon.Must("info")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.Margin(t.Space(0.25), 0, 0, 0))
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)))
	})
}
