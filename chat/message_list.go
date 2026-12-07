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
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.Local(root, "list", func() ui.ListState { return ui.ListState{FollowEnd: true, FollowAnimation: &ui.Smooth} })
	seen := ui.Local(root, "seen", func() int { return len(list) })
	from := *seen
	*seen = len(list)
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.List(state, len(list), func(i int) {
			m := list[i]
			first := i == 0 || !grouped(list[i-1], m)
			last := i == len(list)-1 || !grouped(m, list[i+1])
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(0.5), t.Space(3)), s.Gap(t.Space(1)))
			if first {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				row.Style(s.Margin(t.Space(2), 0, 0, 0))
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *ui.Local(row, "fresh", func() bool { return i >= from }) {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(row, s.Transform{Y: t.Space(4)}, 0)
			}
			row.Children(func() {
				if first && !m.Mine {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(m.Sender).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold))
				}
				shell(m.Mine).Children(func() { ui.Text(m.Text) })
				if last {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					stamp := kit.Muted(when(m.At)).Style(s.FontSize(t.Rem(0.75)))
					if m.Mine {
						// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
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
