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
func Gauge(label string, value func() float64, lo, hi float64, o GaugeOptions) ui.Element {
	c := ui.Current()
	v0 := value()
	if label == "" || !(lo < hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) || !(v0 >= lo && v0 <= hi) {
		panic("feedback: Gauge needs a label and a value within finite lo < hi")
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	t := c.Theme()
	w := t.Space(1.5)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Width(t.Space(36))).Role(ui.RoleMeter).Label(label).
		Range(lo, hi, v0)
	at := ui.AnimateTo(func() float32 {
		v := value()
		return float32((v - lo) / (hi - lo))
	}, ui.Bouncy)
	return root.Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(19))).Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy, rad := r.X+r.W/2, r.Y+r.H-w, r.W/2-w
			angle := at.Get()
			var track, fill ui.Path
			p.Transform(ui.Rotation(180).Around(cx, cy), func() {
				p.StrokePath(track.Circle(cx, cy, rad).Trim(0, 0.5), w, s.Palette.Border)
				if f := min(max(angle, 0), 1); f > 0 {
					p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, 0.5*f), w, s.Palette.Accent)
				}
			})
			x, y := polar(cx, cy, rad-w*2, 180+180*float64(angle))
			var ndl ui.Path
			p.StrokePath(ndl.MoveTo(cx, cy).LineTo(x, y), w, s.Palette.Text)
			p.Fill(ui.Rect{X: cx - w*1.5, Y: cy - w*1.5, W: w * 3, H: w * 3}, s.Palette.Text, w*1.5)
		})
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, value()) }).Style(s.FontWeight(s.Bold), s.Margin(t.Space(1), 0, 0, 0))
	})
}