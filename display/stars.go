package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarsOptions tune Stars.
type StarsOptions struct {
	// Max is the rating scale; zero is five.
	Max int
}

// Stars is a read-only rating with halves and staggered fills.
func Stars(rating float64, o StarsOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 5
	}
	if o.Max <= 0 || !finite(rating) || rating < 0 || rating > float64(o.Max) {
		panic("display: Stars rating must fit the scale")
	}
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))).Children(func() {
		for i := range o.Max {
			fill := min(1, max(0, float32(rating)-float32(i)))
			star := ui.Box().Key(i).Style(s.Width(t.Space(4)), s.Height(t.Space(4)))
			kit.Arrive(star, s.Transform{Scale: 0.5}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Icon(icon.Must("star")).Style(s.Width(s.Fill), s.Height(s.Fill), s.TextColor(s.Palette.Border))
				if fill > 0 {
					ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(t.Space(4)*fill), s.Height(t.Space(4)), s.Overflow(s.ClipX)).Children(func() {
						ui.Icon(icon.Filled("star")).Style(s.Width(t.Space(4)), s.Height(t.Space(4))).Style(s.TextColor(s.Palette.Warning))
					})
				}
			})
		}
	})
}
