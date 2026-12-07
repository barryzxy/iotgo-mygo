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
	t := c.Theme()
	root := shell(m.Mine)
	blocks := mdstream.Segment(m.Text)
	streaming := false
	for _, b := range blocks {
		if !b.Settled {
			streaming = true
		}
	}
	var md markdown.Options
	md.OnLink = func(url string) {
		if ui.SafeToOpen(url) {
			c.OpenURL(url)
		}
	}
	md.CodeBlock = func(b *markdown.CodeBlockView) {
		box := ui.Column().Style(s.AlignSelf(s.Stretch), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		box.Role(ui.RoleGroup).Label(b.Language).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Align(s.Center), s.Padding(t.Space(1), t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(b.Language).Style(s.FontSize(t.Rem(0.8)), s.Grow(1))
				b.CopyButton()
			})
			b.Body()
		})
	}
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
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
