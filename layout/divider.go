package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DividerOptions tune a Divider.
type DividerOptions struct {
	// Label sits on the line's center when set.
	Label string
}

// Divider is a hairline, labeled or not, growing from center.
func Divider(o DividerOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		hair := func(key string) {
			line := ui.Box().Key(key).Style(s.Grow(1), s.Basis(0), s.Height(1), s.Background(s.Palette.Border))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			line.Style(s.ScaleX(grow(line)), s.ScaleY(1))
		}
		hair("start")
		if o.Label != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)))
			hair("end")
		}
	})
}
