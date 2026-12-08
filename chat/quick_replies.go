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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		for i, r := range replies {
			b := kit.Press(ui.ButtonBase().Label(r).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent))).Key(i)
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.12 * unit(bHot.Get())) }, ui.Snappy).Get))
			kit.Arrive(b, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond)
			b.Children(func() { ui.Text(r).Style(s.SingleLine(true)) })
			b.OnClick(func() {
				*chosen = i
				sound.Play(sound.Send)
				kit.Log("QuickReplies", "sent", "index", i)
			})
		}
	})
}
