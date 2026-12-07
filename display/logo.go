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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		glyph := ui.Icon(icon.Must(mark)).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.TextColor(s.Palette.Accent))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		turn := glyph.Keyframes("turn", []ui.Keyframe{{Value: -90}, {At: 200 * time.Millisecond, Value: 0, Ease: ui.EaseOut}})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		glyph.Style(s.Rotate(turn))
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(wordmark).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
	})
}
