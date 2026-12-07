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
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("filter", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Overall, rate(stages[len(stages)-1].Count, stages[0].Count)), s.Palette.Accent)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			for i, stage := range stages {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(stage.Label)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
				kit.Stagger(list, row, i).Children(func() {
					if i > 0 {
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted)).
							Children(func() {
								ui.Icon(icon.Must("arrow-down")).Size(12, 12)
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(rate(stage.Count, stages[i-1].Count)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
							})
					}
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(stage.Label).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(number(stage.Count)).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
					})
					// TODO(mygo 1.0): .Height(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(6)))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					w := bar.AnimateTo("w", float32(float64(stage.Count)/first), ui.Smooth)
					ink := s.Palette.Accent.Alpha(1 - 0.5*float32(i)/float32(len(stages)-1))
					bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						bw := max(t.Space(1), r.W*w)
						p.Fill(ui.Rect{X: r.X + (r.W-bw)/2, Y: r.Y, W: bw, H: r.H}, ink, t.Space(1))
					}))
				})
			}
		})
	})
	return root
}
