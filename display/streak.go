package display

import (
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Streak is a flickering flame beside a rolling day count.
func Streak(days func() int) ui.Element {
	c := ui.Current()
	if days() < 0 {
		panic("display: Streak days must be non-negative")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center))
	return root.Children(func() {
		flame := ui.Icon(icon.Must("flame")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Warning))
		phase := ui.Loop(900*time.Millisecond, ui.Linear)
		flame.Style(s.ScaleX(func() float32 {
			p := phase.Get() * 2
			if p > 1 {
				p = 2 - p
			}
			return 1 + 0.08*p
		}), s.ScaleY(func() float32 {
			p := phase.Get() * 2
			if p > 1 {
				p = 2 - p
			}
			return 1 + 0.08*p
		}))
		kit.Numeric(func() string { return strconv.Itoa(days()) }).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)))
	})
}
