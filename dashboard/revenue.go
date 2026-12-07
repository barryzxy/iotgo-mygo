package dashboard

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RevenueOptions word the card.
type RevenueOptions struct{ Title string }

// Revenue charts a period with its total; cue Select.
func Revenue(points []Point, currency string, period *string, periods []string, o RevenueOptions) ui.Element {
	c := ui.Current()
	if len(points) < 2 || currency == "" || period == nil || len(periods) == 0 {
		panic("dashboard: Revenue needs two points, a currency and periods")
	}
	unique("Revenue", periods)
	at := slices.Index(periods, *period)
	if at < 0 {
		panic(fmt.Sprintf("dashboard: Revenue period %q is not among %q", *period, periods))
	}
	total := 0.0
	for _, p := range points {
		if p.Value < 0 || !finite(p.Value) {
			panic(fmt.Sprintf("dashboard: Revenue point %q needs a finite value of zero or more", p.Label))
		}
		total += p.Value
	}
	if !finite(total) {
		panic("dashboard: Revenue total overflows")
	}
	def(&o.Title, "Revenue")
	first, last := points[0].Value, points[len(points)-1].Value
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("chart-line", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(3), 0, t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			seg := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(0.5)), s.Radius(999), s.Background(s.Palette.Surface))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			x := seg.AnimateTo("thumb", float32(at), ui.Snappy)
			seg.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				w := (r.W - t.Space(1)) / float32(len(periods))
				p.Fill(ui.Rect{X: r.X + t.Space(0.5) + x*w, Y: r.Y + t.Space(0.5), W: w, H: r.H - t.Space(1)}, s.Palette.Background, 999)
			}))
			seg.Children(func() {
				for i, choice := range periods {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(choice)
					on := i == at
					// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(choice).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(t.Space(0.75), t.Space(1)), s.Radius(999)).Checked(on))
					b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Text, unit(on || b.Hovered())), ui.Snappy))
					b.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(choice).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					})
					if b.Clicked() && !on {
						*period = choice
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Revenue", "period", "index", i)
					}
				}
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				typography.Money(total, currency).Bold().FontSize(t.Rem(1.6)).Grow(1).MinWidth(0).
					ContentTransition(ui.ContentTransition{Numeric: true})
				if first > 0 {
					change := 100 * ((last - first) / first)
					if !finite(change) {
						panic("dashboard: Revenue change overflows")
					}
					deltaChip(fmt.Sprintf("%+.1f%%", change))
				}
			})
			// TODO(mygo 1.0): .Height(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			series("Revenue", points, s.Palette.Accent).Style(s.Height(t.Space(30)))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				kit.Muted(points[0].Label).FontSize(t.Rem(0.7)).Grow(1).ContentTransition(ui.ContentTransition{})
				kit.Muted(points[len(points)-1].Label).FontSize(t.Rem(0.7)).Shrink(0).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	return root
}
