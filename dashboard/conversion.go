package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FunnelStage is one conversion stage.
type FunnelStage struct {
	Label string
	Count int
}

// ConversionOptions word the card; Overall takes the end rate.
type ConversionOptions struct{ Title, Overall string }

// Conversion shows a funnel with each step's rate.
func Conversion(stages []FunnelStage, o ConversionOptions) ui.Element {
	c := ui.Current()
	if len(stages) < 2 || stages[0].Count <= 0 {
		panic("dashboard: Conversion needs two stages and a positive first count")
	}
	names := make([]string, len(stages))
	for i, stage := range stages {
		if stage.Count < 0 || i > 0 && stage.Count > stages[i-1].Count {
			panic(fmt.Sprintf("dashboard: Conversion stage %q needs a count no larger than the one before", stage.Label))
		}
		names[i] = stage.Label
	}
	unique("Conversion", names)
	def(&o.Title, "Conversion")
	def(&o.Overall, "%s overall")
	first := float64(stages[0].Count)
	rate := func(a, b int) string {
		if b == 0 {
			return "0%"
		}
		return fmt.Sprintf("%.0f%%", 100*(float64(a)/float64(b)))
	}
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("filter", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Overall, rate(stages[len(stages)-1].Count, stages[0].Count)), s.Palette.Accent)
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			for i, stage := range stages {
				row := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Key(stage.Label)
				kit.Stagger(list, row, i).Children(func() {
					if i > 0 {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted)).
							Children(func() {
								ui.Icon(icon.Must("arrow-down")).Style(s.Width(12), s.Height(12))
								kit.Numeric(rate(stage.Count, stages[i-1].Count)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
							})
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Text(stage.Label).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						kit.Numeric(number(stage.Count)).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
					})
					bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(6)))
					// 补间建一次，宽度在 Draw 里取当前值才会走完这段动画。
					target := float32(float64(stage.Count) / first)
					w := ui.AnimateTo(func() float32 { return target }, ui.Smooth)
					ink := s.Palette.Accent.Alpha(1 - 0.5*float32(i)/float32(len(stages)-1))
					bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						bw := max(t.Space(1), r.W*w.Get())
						p.Fill(ui.Rect{X: r.X + (r.W-bw)/2, Y: r.Y, W: bw, H: r.H}, ink, t.Space(1))
					}))
				})
			}
		})
	})
	return root
}
