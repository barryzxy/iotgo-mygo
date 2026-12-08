package chat

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MessageListOptions tune a MessageList.
type MessageListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
}

// MessageList groups bubbles by sender; new ones slide up.
func MessageList(label string, list []Message, o MessageListOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("chat: MessageList needs a label")
	}
	messages("MessageList", list)
	t := c.Theme()
	size("MessageList", &o.Height, t.Space(90))
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	state := ui.Local(root, "list", func() ui.ListState { return ui.ListState{FollowEnd: true, FollowAnimation: &ui.Smooth} })
	seen := ui.NewSignal[int](len(list))
	from := seen.Peek()
	seen.Set(len(list))
	root.Children(func() {
		ui.List(state, len(list), func(i int) {
			m := list[i]
			first := i == 0 || !grouped(list[i-1], m)
			last := i == len(list)-1 || !grouped(m, list[i+1])
			row := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(0.5), t.Space(3)), s.Gap(t.Space(1)))
			if first {
				row.Style(s.Margin(t.Space(2), 0, 0, 0))
			}
			if *ui.Local(row, "fresh", func() bool { return i >= from }) {
				kit.Arrive(row, s.Transform{Y: t.Space(4)}, 0)
			}
			row.Children(func() {
				if first && !m.Mine {
					kit.Muted(m.Sender).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold))
				}
				shell(m.Mine).Children(func() { ui.Text(m.Text) })
				if last {
					stamp := kit.Muted(when(m.At)).Style(s.FontSize(t.Rem(0.75)))
					if m.Mine {
						stamp.Style(s.AlignSelf(s.End))
					}
				}
			})
		}).Style(s.Grow(1), s.Justify(s.End), s.Padding(0, 0, t.Space(2), 0))
	})
	if len(list) > from {
		theirs := 0
		for _, m := range list[from:] {
			if !m.Mine {
				theirs++
			}
		}
		kit.Log("MessageList", "appended", "count", len(list)-from, "theirs", theirs)
	}
	return root
}

// grouped reports b following a closely from one sender.
func grouped(a, b Message) bool {
	return a.Sender == b.Sender && a.Mine == b.Mine && !b.At.Before(a.At) && b.At.Sub(a.At) < 5*time.Minute
}
