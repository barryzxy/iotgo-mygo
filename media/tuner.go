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
	t := ui.Untrack(c.Theme)
	places := max(0, int(math.Ceil(-math.Log10(o.Step)-1e-9)))
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center))
	return root.Children(func() {
		// 频率是旋钮直接写的宿主字段：1.0 里读数与刻度带要读得到变化，先给它
		// 配一份宿主镜像，旋钮一拧就推进信号，不用等下一轮轮询。
		fr := host(freq)
		knob := choice.Knob(label, freq, lo, hi, choice.KnobOptions{Step: o.Step, Format: fmt.Sprintf("%%.%df", places)})
		knob.OnChange(func() {
			fr.Set(*freq)
			root.SetChanged()
		})
		at := ui.AnimateTo(func() float32 { return float32((fr.Get() - lo) / o.Step) }, ui.Snappy)
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(2))).Children(func() {
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, fr.Get()) }).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
			band := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(12)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			repaintOn(band, at)
			steps := int(math.Round((hi - lo) / o.Step))
			gap, needle := t.Space(1.5), t.Space(0.5)
			band.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
				settling(p, at)
				mid, cur := r.X+r.W/2, at.Get()
				for k := max(0, int(math.Floor(float64(cur-r.W/2/gap)))); k <= steps; k++ {
					x := mid + (float32(k)-cur)*gap
					if x > r.X+r.W {
						break
					}
					tall, v := r.H*0.25, lo+float64(k)*o.Step
					if int(math.Round(v/o.Step))%10 == 0 {
						tall = r.H * 0.45
						// 1.0 的 Painter.Text 收一份排好版的 text.Layout，字号在这一处定下。
						p.Text(p.ShapeText(fmt.Sprintf("%.*f", places, v), s.Of(s.FontSize(t.Rem(0.65))), 0), x+t.Space(0.75), r.Y+t.Space(1), s.Palette.TextMuted)
					}
					p.Fill(ui.Rect{X: x - 0.5, Y: r.Y + r.H - tall, W: 1, H: tall}, s.Palette.TextMuted, 0)
				}
				p.Fill(ui.Rect{X: mid - needle/2, Y: r.Y, W: needle, H: r.H}, s.Palette.Accent, needle/2)
			}))
		})
	})
}
