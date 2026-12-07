package datetime

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SunArc moves the sun along an arc, sunrise to sunset.
func SunArc(sunrise, sunset time.Time) ui.Element {
	c := ui.Current()
	if !sunset.After(sunrise) {
		panic("datetime: SunArc needs a sunset after its sunrise")
	}
	t := c.Theme()
	loc := locale()
	// The sun moves once a minute, on the minute.
	now := c.Now().Truncate(time.Minute)
	span := sunset.Sub(sunrise)
	f := float32(min(max(now.Sub(sunrise), 0), span)) / float32(span)
	if now.Before(sunset) {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(now.Add(time.Minute).Sub(c.Now()))
	}
	at := func(x time.Time) string { return i18n.FormatDate(loc, x, i18n.DateOptions{Skeleton: "jm"}) }
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))).Role(ui.RoleMeter).Label(at(sunrise)+" – "+at(sunset)).
		Range(0, 1, float64(f))
	return root.Children(func() {
		arc := ui.Box().Style(s.Width(t.Space(42)), s.Height(t.Space(24)))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		shown := ui.AnimateTo(func() float32 { return f }, ui.Smooth).Get()
		up := f > 0 && f < 1
		arc.Draw(func(p *ui.Painter, r ui.Rect) {
			pad := t.Space(3)
			rad := min(r.W/2-pad, r.H-2*pad)
			cx, cy := r.X+r.W/2, r.Y+r.H-pad
			path := func() *ui.Path {
				var l ui.Path
				for i := 0; i <= 48; i++ {
					a := math.Pi * (1 - float64(i)/48)
					x, y := cx+rad*float32(math.Cos(a)), cy-rad*float32(math.Sin(a))
					if i == 0 {
						l.MoveTo(x, y)
					} else {
						l.LineTo(x, y)
					}
				}
				return &l
			}
			segment(p, r.X+pad, cy, r.X+r.W-pad, cy, 1, s.Palette.Border)
			p.StrokePath(path(), 1, s.Palette.Border)
			if shown > 0 {
				p.StrokePath(path().Trim(0, shown), t.Space(0.75), s.Palette.Warning)
			}
			sun := s.Palette.TextMuted
			if up {
				sun = s.Palette.Warning
			}
			a := math.Pi * (1 - float64(shown))
			var dot ui.Path
			p.FillPath(dot.Circle(cx+rad*float32(math.Cos(a)), cy-rad*float32(math.Sin(a)), t.Space(2)), sun)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			kit.Muted(at(sunrise))
			kit.Muted(at(sunset))
		})
	})
}
