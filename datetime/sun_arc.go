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
	t := ui.Untrack(c.Theme)
	loc := locale()
	span := sunset.Sub(sunrise)
	// 太阳一分钟一挪，落在整分上：等下一次整分，或者日落之后不再醒。
	at := waking(func(now time.Time) time.Duration {
		if !now.Before(sunset) {
			return 0
		}
		return now.Truncate(time.Minute).Add(time.Minute).Sub(now)
	})
	f := func() float32 {
		now := at.Get()
		return float32(min(max(now.Sub(sunrise), 0), span)) / float32(span)
	}
	up := func() bool {
		x := f()
		return x > 0 && x < 1
	}
	atLabel := func(x time.Time) string { return i18n.FormatDate(loc, x, i18n.DateOptions{Skeleton: "jm"}) }
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))).Role(ui.RoleMeter).Label(atLabel(sunrise)+" – "+atLabel(sunset)).
		Range(0, 1, func() float64 { return float64(f()) })
	return root.Children(func() {
		arc := ui.Box().Style(s.Width(t.Space(42)), s.Height(t.Space(24)))
		// 插值自己带着走：effect 盯它，动一格就重画一格。
		shown := ui.AnimateTo(f, ui.Smooth)
		ui.Effect(func() { _ = shown.Get(); arc.Repaint() })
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
			k := shown.Peek()
			segment(p, r.X+pad, cy, r.X+r.W-pad, cy, 1, s.Palette.Border)
			p.StrokePath(path(), 1, s.Palette.Border)
			if k > 0 {
				p.StrokePath(path().Trim(0, k), t.Space(0.75), s.Palette.Warning)
			}
			sun := s.Palette.TextMuted
			if up() {
				sun = s.Palette.Warning
			}
			a := math.Pi * (1 - float64(k))
			var dot ui.Path
			p.FillPath(dot.Circle(cx+rad*float32(math.Cos(a)), cy-rad*float32(math.Sin(a)), t.Space(2)), sun)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			kit.Muted(atLabel(sunrise))
			kit.Muted(atLabel(sunset))
		})
	})
}
