package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkPreview is a title, host and image card; fades in.
func LinkPreview(title, host string, image *ui.Bitmap) ui.Element {
	c := ui.Current()
	if title == "" || host == "" {
		panic(fmt.Sprintf("chat: LinkPreview %q needs a title and a host", title))
	}
	t := c.Theme()
	root := kit.Card().AlignSelf(s.Start).Width(t.Space(70)).Clip().Role(ui.RoleGroup).Label(title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if image != nil {
			ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.AspectRatio(1.9))
		}
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(2), t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Must("link")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
				kit.Muted(host).FontSize(t.Rem(0.8)).SingleLine()
			})
			ui.Text(title).Style(s.FontWeight(s.Bold))
		})
	})
}
