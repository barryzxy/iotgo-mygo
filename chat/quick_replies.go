package chat

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickReplies are reply chips; the tapped one sends.
func QuickReplies(label string, replies []string, chosen *int) ui.Element {
	c := ui.Current()
	if label == "" || len(replies) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(replies) {
		panic(fmt.Sprintf("chat: QuickReplies %q needs a label, replies and a choice or -1", label))
	}
	for _, r := range replies {
		if r == "" {
			panic(fmt.Sprintf("chat: QuickReplies %q replies must not be empty", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		for i, r := range replies {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(r).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent)))
			b.Background(b.AnimateColor("bg", s.Palette.Accent.Alpha(0.12*unit(b.Hovered())), ui.Snappy))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(b, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond)
			b.Children(func() { ui.Text(r).Style(s.SingleLine(true)) })
			if b.Clicked() {
				*chosen = i
				root.SetChanged()
				sound.Play(sound.Send)
				kit.Log("QuickReplies", "sent", "index", i)
			}
		}
	})
}
