package chat

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BubbleOptions tune a Bubble.
type BubbleOptions struct {
	// ShowTime shows the message time under the text.
	ShowTime bool
}

// Bubble is one message, mine on the right in accent.
func Bubble(m Message, o BubbleOptions) ui.Element {
	c := ui.Current()
	messages("Bubble", []Message{m})
	t := c.Theme()
	root := shell(m.Mine)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		ui.Text(m.Text)
		if o.ShowTime {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(when(m.At)).Style(s.FontSize(t.Rem(0.75)), s.AlignSelf(s.End), s.Opacity(0.7)).
				ContentTransition(ui.ContentTransition{})
		}
	})
}
