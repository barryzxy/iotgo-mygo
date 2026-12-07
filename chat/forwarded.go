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
	t := c.Theme()
	root := shell(m.Mine)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Opacity(0.75)).Children(func() {
			ui.Icon(icon.Must("forward")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(sprintf(o.From, from)).Style(s.Italic(true), s.FontSize(t.Rem(0.75)), s.SingleLine(true))
		})
		ui.Text(m.Text)
	})
}
