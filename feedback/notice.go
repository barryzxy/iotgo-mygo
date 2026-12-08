package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Notice is a centered message that scales in.
func Notice(glyph, title, body string) ui.Element {
	c := ui.Current()
	if title == "" {
		panic("feedback: Notice needs a title")
	}
	t := ui.Untrack(c.Theme)
	svg := icon.Must(glyph)
	root := ui.Column().Style(s.AlignSelf(s.Center), s.MaxWidth(t.Space(100)), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6), t.Space(8)), s.Radius(t.Radius+2), s.Background(s.Palette.
		Surface)).Role(ui.RoleStatus).Label(title)
	kit.Arrive(root, s.Transform{Scale: 0.94}, 0)
	return root.Children(func() {
		ui.Icon(svg).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		ui.Text(title).Style(s.FontWeight(s.Bold), s.TextAlign(s.Center))
		if body != "" {
			kit.Muted(body).Style(s.TextAlign(s.Center))
		}
	})
}
