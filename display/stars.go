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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))).Children(func() {
		for i := range o.Max {
			fill := min(1, max(0, float32(rating)-float32(i)))
			star := ui.Box().Key(i).Style(s.Width(t.Space(4)), s.Height(t.Space(4)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(star, s.Transform{Scale: 0.5}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Icon(icon.Must("star")).Style(s.Width(s.Fill), s.Height(s.Fill), s.TextColor(s.Palette.Border))
				if fill > 0 {
					// TODO(mygo 1.0): .Width(t.Space(4) * fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(t.Space(4)*fill), s.Height(t.Space(4)), s.Overflow(s.ClipX)).Children(func() {
						ui.Icon(icon.Filled("star")).Style(s.Width(t.Space(4)), s.Height(t.Space(4))).Style(s.TextColor(s.Palette.Warning))
					})
				}
			})
		}
	})
}
