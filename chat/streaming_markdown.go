package chat

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/mdstream"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// StreamingMarkdown renders growing Markdown block by block.
func StreamingMarkdown(c *ui.Context, m Message) ui.Element {
	messages("StreamingMarkdown", []Message{m})
	t := c.Theme()
	root := shell(c, m.Mine)
	if m.Mine {
		root.AlignSelf(ui.End)
	}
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
	md.CodeBlock = func(c *ui.Context, b *markdown.CodeBlockView) {
		box := ui.Column(c).AlignSelf(ui.Stretch).Clip().Radius(t.Radius).Background(t.Background).Border(1, t.Border)
		box.Role(ui.RoleGroup).Label(b.Language).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Padding(t.Space(1), t.Space(2)).Children(func() {
				kit.Muted(c, b.Language).FontSize(t.Rem(0.8)).Grow(1)
				b.CopyButton(c)
			})
			b.Body(c)
		})
	}
	kit.Arrive(root, ui.Pose{Y: t.Space(2), Fade: 1}, 0)
	return root.Children(func() {
		for _, b := range blocks {
			markdown.View(c, b.Text, &md)
		}
		if streaming {
			// A caret marks an unfinished stream.
			ui.Box(c).Label("streaming").Width(6).Height(t.FontSize).Background(t.Text)
		}
	})
}
