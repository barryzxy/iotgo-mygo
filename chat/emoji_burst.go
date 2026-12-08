package chat

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmojiBurst is a big emoji message that bounces.
func EmojiBurst(emoji string) ui.Element {
	c := ui.Current()
	if emoji == "" {
		panic("chat: EmojiBurst needs an emoji")
	}
	t := c.Theme()
	root := ui.Text(emoji).Style(s.FontSize(t.Rem(3)), s.AlignSelf(s.Start)).Label(emoji)
	k := root.Keyframes("burst", []ui.Keyframe{
		{Value: 0.2},
		{At: 140 * time.Millisecond, Value: 1.15, Ease: ui.EaseOut},
		{At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	return root.Style(s.ScaleX(k), s.ScaleY(k))
}
