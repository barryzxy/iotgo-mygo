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
	root := shell(false).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleStatus).Label(label)
	ph := float64(root.Loop("bounce", 900*time.Millisecond, ui.Linear))
	return root.Children(func() {
		for i := range 3 {

			lift := math.Max(0, math.Sin(2*math.Pi*(ph-float64(i)*0.15)))
			ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.Radius(999), s.Background(s.Palette.TextMuted)).Style(s.Translate(0, -float32(lift)*t.Space(1.5))).Key(i)

		}
	})
}
