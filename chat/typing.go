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
	t := ui.Untrack(c.Theme)
	root := shell(false).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleStatus).Label(label)
	// 三个点错开相位：循环值一份，每颗点读自己的那一段。
	ph := ui.Loop(900*time.Millisecond, ui.Linear)
	lift := func(i int) float32 {
		return float32(math.Max(0, math.Sin(2*math.Pi*(float64(ph.Get())-float64(i)*0.15))))
	}
	return root.Children(func() {
		for i := range 3 {
			dot := ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.Radius(999), s.Background(s.Palette.TextMuted)).Key(i)
			dot.Style(s.Y(func() float32 { return -lift(i) * t.Space(1.5) }))
		}
	})
}
