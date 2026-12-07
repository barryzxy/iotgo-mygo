package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attention pulses a ring around its content while on.
func Attention(on bool, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("feedback: Attention needs content")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		content()
		if on {
			// TODO(mygo 1.0): .Radius(t.Radius + t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ring := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(t.Radius+t.Space(1))).PassThrough(true)
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			k := ring.Loop("pulse", 1400*time.Millisecond, ui.EaseOut)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			ring.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Accent.Alpha(0.7*(1-k)))).Style(s.ScaleX(1+0.08*k), s.ScaleY(1+0.08*k))
		}
	})
}
