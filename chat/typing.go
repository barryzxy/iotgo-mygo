package chat

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Typing is three dots bouncing in a bubble.
func Typing(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("chat: Typing needs a label")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := shell(false).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleStatus).Label(label)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
	ph := float64(root.Loop("bounce", 900*time.Millisecond, ui.Linear))
	return root.Children(func() {
		for i := range 3 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			lift := math.Max(0, math.Sin(2*math.Pi*(ph-float64(i)*0.15)))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.Radius(999), s.Background(s.Palette.TextMuted)).Style(s.Translate(0, -float32(lift)*t.Space(1.5)))
		}
	})
}
