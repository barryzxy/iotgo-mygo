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
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.AlignSelf(s.Start), s.Width(t.Space(70)), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(title)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		// 有图才有封面：一次建好，没有再变。
		if image != nil {
			ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.AspectRatio(1.9))
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(2), t.Space(3))).Children(func() {
			ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Must("link")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				kit.Muted(host).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
			})
			ui.Text(title).Style(s.FontWeight(s.Bold))
		})
	})
}
