package chat

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ForwardedOptions word the header, "%s" taking the source.
type ForwardedOptions struct {
	From string
}

// Forwarded is a "forwarded from" header in a bubble.
func Forwarded(from string, m Message, o ForwardedOptions) ui.Element {
	c := ui.Current()
	if from == "" {
		panic("chat: Forwarded needs a source")
	}
	messages("Forwarded", []Message{m})
	def(&o.From, "Forwarded from %s")
	t := ui.Untrack(c.Theme)
	root := shell(m.Mine)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Opacity(0.75)).Children(func() {
			ui.Icon(icon.Must("forward")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(sprintf(o.From, from)).Style(s.Italic(true), s.FontSize(t.Rem(0.75)), s.SingleLine(true))
		})
		ui.Text(m.Text)
	})
}
