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
	t := ui.Untrack(c.Theme)
	root := shell(m.Mine)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		ui.Text(m.Text)
		if o.ShowTime {
			ui.Text(when(m.At)).Style(s.FontSize(t.Rem(0.75)), s.AlignSelf(s.End), s.Opacity(0.7)).
				ContentTransition(ui.ContentTransition{})
		}
	})
}
