package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var wipe = replay(600*time.Millisecond, ui.EaseInOut)

// Wipe reveals text by a moving clip; run replays it.
func Wipe(run *ui.Signal[uint64], text string) ui.Element {
	if text == "" {
		panic("motion: Wipe needs text")
	}
	k := runFrames(run, wipe)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		ui.Text(text).Style(s.NoWrap(true), s.Opacity(0)).Role(ui.RoleNone)
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(0), s.Width(func() s.Length { return s.Percent(100 * k.Get()) }), s.Overflow(s.ClipX)).Children(func() {
			ui.Text(text).Style(s.NoWrap(true))
		})
	})
}
