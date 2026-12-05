package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Hint is muted help text with an info icon.
func Hint(c *ui.Context, text string) ui.Element {
	if text == "" {
		panic("feedback: Hint needs text")
	}
	t := c.Theme()
	root := ui.Row(c).Gap(t.Space(1.5)).AlignItems(ui.Start).TextColor(t.TextMuted)
	kit.Arrive(root, ui.Pose{Fade: 1}, 0)
	return root.Children(func() {
		ui.Icon(c, icon.Must("info")).Size(theme.IconSizePx, theme.IconSizePx).Margin(t.Space(0.25), 0, 0, 0)
		ui.Text(c, text).FontSize(t.Rem(0.85))
	})
}
