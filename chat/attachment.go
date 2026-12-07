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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(name).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)))
	root.Background(root.AnimateColor("bg", t.Surface.Mix(t.SurfaceHover, unit(root.Hovered())), ui.Snappy))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.
			Accent)).Children(func() { ui.Icon(icon.Must("file")).Size(theme.IconSizePx, theme.IconSizePx) })
		ui.Column().Children(func() {
			ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
			typography.Bytes(bytes).FontSize(t.Rem(0.8)).TextColor(s.Palette.TextMuted)
		})
	})
	if kit.Clicked(root, sound.Tap) {
		kit.Log("Attachment", "opened", "bytes", bytes)
	}
	return root
}
