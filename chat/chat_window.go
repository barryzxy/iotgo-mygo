package chat

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatWindowOptions tune a ChatWindow and its parts.
type ChatWindowOptions struct {
	// Height of the message list; zero gives the default.
	Height   float32
	Avatar   *ui.Bitmap
	Header   ChatHeaderOptions
	Composer ComposerOptions
}

// ChatWindow joins a header, a message list and a composer.
func ChatWindow(name, status string, list []Message, onSend func(text string), o ChatWindowOptions) (root, send, voice, video, attach ui.Element) {
	c := ui.Current()
	if name == "" || status == "" || onSend == nil {
		panic("chat: ChatWindow needs a name, a status and a send func")
	}
	messages("ChatWindow", list)
	size("ChatWindow", &o.Height, c.Theme().Space(90))
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(name)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	draft := ui.Local(root, "draft", func() string { return "" })
	root.Children(func() {
		var v, d, box ui.Element
		_, v, d = ChatHeader(name, status, o.Avatar, o.Header)
		voice, video = v, d
		MessageList(name, list, MessageListOptions{Height: o.Height}).Style(s.Grow(1))
		box, send, attach = Composer(draft, onSend, o.Composer)
		box.OnChange(func() {
			root.SetChanged()
		})
	})
	voice.OnClick(func() {
		kit.Log("ChatWindow", "voice")
	})
	video.OnClick(func() {
		kit.Log("ChatWindow", "video")
	})
	attach.OnClick(func() {
		kit.Log("ChatWindow", "attach")
	})
	return root, send, voice, video, attach
}
