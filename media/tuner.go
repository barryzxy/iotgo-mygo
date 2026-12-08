package media

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TunerOptions tune a Tuner.
type TunerOptions struct {
	// Step is one detent; zero gives 0.1.
	Step float64
	// Format writes the frequency; "%.1f MHz" when empty.
	Format string
}

// Tuner is a dial over a sliding band.
func Tuner(label string, freq *float64, lo, hi float64, o TunerOptions) ui.Element {
	c := ui.Current()
	if o.Step == 0 {
		o.Step = 0.1
	}
	def(&o.Format, "%.1f MHz")
	t := c.Theme()
	places := max(0, int(math.Ceil(-math.Log10(o.Step)-1e-9)))
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center))
	return root.Children(func() {
		choice.Knob(label, freq, lo, hi, choice.KnobOptions{Step: o.Step, Format: fmt.Sprintf("%%.%df", places)}).OnChange(func() {
			root.SetChanged()
		})
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(2))).Children(func() {
			kit.Numeric(fmt.Sprintf(o.Format, *freq)).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
			band := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(12)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			at := band.AnimateTo("at", float32((*freq-lo)/o.Step), ui.Snappy)
			steps := int(math.Round((hi - lo) / o.Step))
			gap, needle := t.Space(1.5), t.Space(0.5)
			band.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
				mid := r.X + r.W/2
				for k := max(0, int(math.Floor(float64(at-r.W/2/gap)))); k <= steps; k++ {
					x := mid + (float32(k)-at)*gap
					if x > r.X+r.W {
						break
					}
					tall, v := r.H*0.25, lo+float64(k)*o.Step
					if int(math.Round(v/o.Step))%10 == 0 {
						tall = r.H * 0.45
						p.Text(x+t.Space(0.75), r.Y+t.Space(1), fmt.Sprintf("%.*f", places, v), t.Rem(0.65), s.Palette.TextMuted)
					}
					p.Fill(ui.Rect{X: x - 0.5, Y: r.Y + r.H - tall, W: 1, H: tall}, s.Palette.TextMuted, 0)
				}
				p.Fill(ui.Rect{X: mid - needle/2, Y: r.Y, W: needle, H: r.H}, s.Palette.Accent, needle/2)
			}))
		})
	})
}
