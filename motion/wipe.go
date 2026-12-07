package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var wipe = replay(600*time.Millisecond, ui.EaseInOut)

// Wipe reveals text by a moving clip; run replays it.
func Wipe(run uint64, text string) ui.Element {
	if text == "" {
		panic("motion: Wipe needs text")
	}
	root := ui.Box().Style(s.AlignSelf(s.Start))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	k := root.Keyframes("crychic.wipe", wipe, ui.KeyframeOptions{Run: run})
	return root.Children(func() {
		ui.Text(text).Style(s.NoWrap(true), s.Opacity(0)).Role(ui.RoleNone)
		// TODO(mygo 1.0): .WidthPercent(100 * k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(0), s.Width(s.Percent(100*k)), s.Overflow(s.ClipX)).Children(func() {
			ui.Text(text).Style(s.NoWrap(true))
		})
	})
}
