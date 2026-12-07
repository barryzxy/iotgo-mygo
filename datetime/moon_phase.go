package datetime

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MoonPhaseOptions tune a MoonPhase.
type MoonPhaseOptions struct {
	// Names name the eight phases from new moon.
	Names [8]string
}

// synodic is the days from new moon to new moon.
const synodic = 29.530588853

// newMoon is a known new moon.
var newMoon = time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC)

// MoonPhase draws the moon as lit on day.
func MoonPhase(day time.Time, o MoonPhaseOptions) ui.Element {
	c := ui.Current()
	if day.IsZero() {
		panic("datetime: MoonPhase needs a day")
	}
	if o.Names == ([8]string{}) {
		o.Names = [8]string{"New moon", "Waxing crescent", "First quarter", "Waxing gibbous", "Full moon",
			"Waning gibbous", "Last quarter", "Waning crescent"}
	}
	t := c.Theme()
	cycles := day.Sub(newMoon).Hours() / 24 / synodic
	name := o.Names[int((cycles-math.Floor(cycles))*8+0.5)%8]
	size := t.Space(16)
	root := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true)).Role(ui.RoleImage).Label(name).Tooltip(name)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	shown := float64(root.AnimateTo("cycles", float32(cycles), ui.Smooth))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Scale: 0.8}, 0).Draw(func(p *ui.Painter, r ui.Rect) {
		f := shown - math.Floor(shown)
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-1
		var disc ui.Path
		p.FillPath(disc.Circle(cx, cy, rad), s.Palette.Surface)
		p.StrokePath(&disc, 1, s.Palette.Border)
		side, k := float32(1), float32(math.Cos(2*math.Pi*f))
		if f > 0.5 {
			side = -1
		}
		const n = 32
		var lit ui.Path
		for i := 0; i <= n; i++ {
			a := math.Pi * float64(i) / n
			x, y := cx+side*rad*float32(math.Sin(a)), cy-rad*float32(math.Cos(a))
			if i == 0 {
				lit.MoveTo(x, y)
			} else {
				lit.LineTo(x, y)
			}
		}
		for i := n; i >= 0; i-- {
			a := math.Pi * float64(i) / n
			lit.LineTo(cx+side*k*rad*float32(math.Sin(a)), cy-rad*float32(math.Cos(a)))
		}
		p.FillPath(lit.Close(), s.Palette.Warning)
	})
}
