package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InlineMessage is tone icon and text fading in.
func InlineMessage(tone Tone, text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("feedback: InlineMessage needs text")
	}
	t := ui.Untrack(c.Theme)
	col, glyph := look(t, tone)
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start)).Role(ui.RoleStatus).Label(text)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(col))
		ui.Text(text).Style(s.TextColor(t.Text.Mix(col, 0.35)))
	})
}
