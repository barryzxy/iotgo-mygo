package chat

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// MarkdownMessage is a bubble rendered with ui/markdown.
func MarkdownMessage(m Message) ui.Element {
	c := ui.Current()
	messages("MarkdownMessage", []Message{m})
	t := ui.Untrack(c.Theme)
	root := shell(false)
	if m.Mine {
		root.Style(s.AlignSelf(s.End))
	}
	md := &markdown.Options{}
	// 1.0 的锚点归视图自己：点到 #某节 就把锚点写进信号，视图滚过去；
	// 同名的标题它也只认最靠前的那个。
	anchor := ui.NewSignal("")
	md.Anchor = anchor.Get
	md.OnLink = func(url string) bool {
		switch {
		case strings.HasPrefix(url, "#"):
			anchor.Set(url)
			sound.Play(sound.Open)
			kit.Log("MarkdownMessage", "anchor")
		case ui.SafeToOpen(url):
			c.OpenURL(url)
			sound.Play(sound.Open)
			kit.Log("MarkdownMessage", "link")
		}
		// 两个分支已经把「滚锚点」与「开外链」做完了，而且比内建多播一声、多记一条：
		// 回 false 会让视图再滚一次、再开一次，所以这里一律说「我接住了」。beta.14
		// 里 OnLink 非空本就独占这条链接，恒 true 才是升级前的行为。
		return true
	}
	md.CodeBlock = func(b *markdown.CodeBlockView) {
		box := ui.Column().Style(s.AlignSelf(s.Stretch), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		box.Role(ui.RoleGroup).Label(b.Language).Direction(ui.LeftToRight).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Padding(t.Space(1), t.Space(2))).Children(func() {
				kit.Muted(b.Language).Style(s.FontSize(t.Rem(0.8)), s.Grow(1))
				// 复制归 CopyButton：1.0 的 OnClick 是替换不是追加，也顺手带上
				// 那一声提示音。
				button.CopyButton("Copy", b.Code())
			})
			b.Body()
		})
	}
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		markdown.View(m.Text, md)
	})
}
