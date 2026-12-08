package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Logo is a mark and wordmark; the mark turns in.
func Logo(mark, wordmark string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	turn := ui.Keyframes([]ui.Keyframe{
		{Value: -90},
		{At: 200 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
	})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		glyph := ui.Icon(icon.Must(mark)).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.TextColor(s.Palette.Accent))
		glyph.Style(s.Rotate(func() float32 { return turn.Get() }))
		ui.Text(wordmark).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
	})
}
