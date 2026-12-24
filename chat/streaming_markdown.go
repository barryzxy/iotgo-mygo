package chat

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/mdstream"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// StreamingMarkdown renders growing Markdown block by block.
func StreamingMarkdown(m Message) ui.Element {
	c := ui.Current()
	messages("StreamingMarkdown", []Message{m})
	t := ui.Untrack(c.Theme)
	root := shell(m.Mine)
	blocks := mdstream.Segment(m.Text)
	streaming := false
	for _, b := range blocks {
		if !b.Settled {
			streaming = true
		}
	}
	var md markdown.Options
	md.OnLink = func(url string) bool {
		if ui.SafeToOpen(url) {
			c.OpenURL(url)
		}
		// 恒返回 true：beta.15 起 false 会把这条链接交回视图做内建回退，而这一份
		// 回调在 beta.14 是唯一入口（它没开的那条链接原本就什么都不发生）。流式那
		// 一段不该因为升级就多滚一次锚点，所以到此为止。
		return true
	}
	md.CodeBlock = func(b *markdown.CodeBlockView) {
		box := ui.Column().Style(s.AlignSelf(s.Stretch), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		box.Role(ui.RoleGroup).Label(b.Language).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Padding(t.Space(1), t.Space(2))).Children(func() {
				kit.Muted(b.Language).Style(s.FontSize(t.Rem(0.8)), s.Grow(1))
				b.CopyButton()
			})
			b.Body()
		})
	}
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		for _, b := range blocks {
			markdown.View(b.Text, &md)
		}
		if streaming {
			// A caret marks an unfinished stream.
			ui.Box().Label("streaming").Style(s.Width(6), s.Height(t.FontSize), s.Background(s.Palette.Text))
		}
	})
}
