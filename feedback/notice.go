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
	t := c.Theme()
	svg := icon.Must(glyph)
	// TODO(mygo 1.0): .MaxWidth(t.Space(100)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Center), s.MaxWidth(t.Space(100)), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6), t.Space(8)), s.Radius(t.Radius+2), s.Background(s.Palette.
		Surface)).Role(ui.RoleStatus).Label(title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.94}, 0)
	return root.Children(func() {
		ui.Icon(svg).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		ui.Text(title).Style(s.FontWeight(s.Bold), s.TextAlign(s.Center))
		if body != "" {
			kit.Muted(body).Style(s.TextAlign(s.Center))
		}
	})
}
