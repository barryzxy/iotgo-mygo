package feedback

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GaugeOptions tune a Gauge.
type GaugeOptions struct {
	// Format writes the value; "%.0f" when empty.
	Format string
}

// Gauge is a half circle whose needle springs.
func Gauge(label string, value, lo, hi float64, o GaugeOptions) ui.Element {
	c := ui.Current()
	if label == "" || !(lo < hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) || !(value >= lo && value <= hi) {
		panic("feedback: Gauge needs a label and a value within finite lo < hi")
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	t := c.Theme()
	w := t.Space(1.5)
	// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Width(t.Space(36))).Role(ui.RoleMeter).Label(label).
		Range(lo, hi, value)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	at := root.AnimateTo("needle", float32((value-lo)/(hi-lo)), ui.Bouncy)
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(19)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(19))).Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy, rad := r.X+r.W/2, r.Y+r.H-w, r.W/2-w
			var track, fill ui.Path
			p.Transform(ui.Rotation(180).Around(cx, cy), func() {
				p.StrokePath(track.Circle(cx, cy, rad).Trim(0, 0.5), w, s.Palette.Border)
				if f := min(max(at, 0), 1); f > 0 {
					p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, 0.5*f), w, s.Palette.Accent)
				}
			})
			x, y := polar(cx, cy, rad-w*2, 180+180*float64(at))
			var needle ui.Path
			p.StrokePath(needle.MoveTo(cx, cy).LineTo(x, y), w, s.Palette.Text)
			p.Fill(ui.Rect{X: cx - w*1.5, Y: cy - w*1.5, W: w * 3, H: w * 3}, s.Palette.Text, w*1.5)
		})
		// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprintf(o.Format, value)).Style(s.FontWeight(s.Bold), s.Margin(t.Space(1), 0, 0, 0))
	})
}
