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
	// TODO(mygo 1.0): .FontSize(t.Rem(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Text(emoji).Style(s.FontSize(t.Rem(3)), s.AlignSelf(s.Start)).Label(emoji)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	k := root.Keyframes("burst", []ui.Keyframe{
		{Value: 0.2},
		{At: 140 * time.Millisecond, Value: 1.15, Ease: ui.EaseOut},
		{At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return root.Style(s.ScaleX(k), s.ScaleY(k))
}
