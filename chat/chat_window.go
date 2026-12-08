package chat

import (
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
	t := ui.Untrack(c.Theme)
	size("ChatWindow", &o.Height, t.Space(90))
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(name)
	// 草稿只活在这次装配里：Composer 会拿它的镜像把输入写回来。
	draft := ""
	root.Children(func() {
		var v, d ui.Element
		_, v, d = ChatHeader(name, status, o.Avatar, o.Header)
		voice, video = v, d
		MessageList(name, list, MessageListOptions{Height: o.Height}).Style(s.Grow(1))
		_, send, attach = Composer(&draft, onSend, o.Composer)
	})
	// 这三颗按钮的音与日志在 ChatHeader / Composer 里已经各自安好：1.0 的
	// OnClick 是替换不是追加，这里再挂只会把它们的回调顶掉。
	return root, send, voice, video, attach
}
