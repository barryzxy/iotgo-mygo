package chat

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatHeaderOptions name the call buttons.
type ChatHeaderOptions struct {
	Voice, Video string
}

// ChatHeader shows avatar, name, status and call buttons.
func ChatHeader(name, status string, image *ui.Bitmap, o ChatHeaderOptions) (root, voice, video ui.Element) {
	c := ui.Current()
	if name == "" || status == "" {
		panic(fmt.Sprintf("chat: ChatHeader %q needs a name and a status", name))
	}
	def(&o.Voice, "Voice call")
	def(&o.Video, "Video call")
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(name)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Children(func() {
			display.Avatar(name, image)
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(status).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
			voice = round(o.Voice, "phone")
			video = round(o.Video, "video")
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
	})
	voice.OnClick(func() {
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("ChatHeader", "voice")
	})
	video.OnClick(func() {
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("ChatHeader", "video")
	})
	return root, voice, video
}
