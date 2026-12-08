package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attachment is a file chip showing its size.
func Attachment(name string, bytes int64) ui.Element {
	c := ui.Current()
	if name == "" || bytes < 0 {
		panic(fmt.Sprintf("chat: Attachment %q needs a name and a size", name))
	}
	t := ui.Untrack(c.Theme)
	root := kit.Press(ui.ButtonBase().Label(name).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)))
	rootHot := kit.
		Hover(root)

	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Surface.Mix(t.SurfaceHover, unit(rootHot.Get())) }, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.
			Accent)).Children(func() { ui.Icon(icon.Must("file")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		ui.Column().Children(func() {
			ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
			typography.Bytes(bytes).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted))
		})
	})
	kit.Click(root, sound.Tap, func() {
		kit.Log("Attachment", "opened", "bytes", bytes)
	})
	return root
}
