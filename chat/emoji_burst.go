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
	t := ui.Untrack(c.Theme)
	root := ui.Text(emoji).Style(s.FontSize(t.Rem(3)), s.AlignSelf(s.Start)).Label(emoji)
	// 弹一下是建件时造一份关键帧，缩放读它的进度。
	k := ui.Keyframes([]ui.Keyframe{
		{Value: 0.2},
		{At: 140 * time.Millisecond, Value: 1.15, Ease: ui.EaseOut},
		{At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	return root.Style(s.ScaleX(func() float32 { return k.Get() }), s.ScaleY(func() float32 { return k.Get() }))
}
