package dashboard

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UsersOptions word the card.
type UsersOptions struct{ Title string }

// Users charts active users as bars; hover shows a day.
func Users(points []Point, o UsersOptions) ui.Element {
	c := ui.Current()
	if len(points) < 2 || len(points) > 31 {
		panic("dashboard: Users needs 2–31 points")
	}
	peak := 0.0
	for _, point := range points {
		if point.Label == "" || point.Value < 0 || !finite(point.Value) {
			panic(fmt.Sprintf("dashboard: Users point %q needs a label and a count of zero or more", point.Label))
		}
		peak = max(peak, point.Value)
	}
	if peak == 0 {
		peak = 1
	}
	def(&o.Title, "Active users")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("users", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			hover := -1
			// TODO(mygo 1.0): .Height(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chart := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(28)), s.Gap(t.Space(1)), s.Align(s.Stretch))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := chart.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			chart.Children(func() {
				for i, point := range points {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					col := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill))
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					on := col.Hovered()
					if on {
						hover = i
					}
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					h := col.AnimateTo("h", float32(point.Value/peak), ui.Smooth)
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					ink := col.AnimateColor("ink", s.Palette.Accent.Alpha(0.35+0.65*unit(on || i == len(points)-1)), ui.Snappy)
					col.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						bh := max(t.Space(0.5), r.H*h*grow)
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - bh, W: r.W, H: bh}, ink, t.Space(0.75))
					}))
				}
			})
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(points[0].Label).Style(s.FontSize(t.Rem(0.7)), s.Grow(1))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(points[len(points)-1].Label).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
			shown := len(points) - 1
			if hover >= 0 {
				shown = hover
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), 0, 0, 0), s.BorderColor(s.Palette.
				Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(number(points[shown].Value)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.5)), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(points[shown].Label).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
					ContentTransition(ui.ContentTransition{})
				if prev := points[max(shown-1, 0)].Value; shown > 0 && prev > 0 {
					change := 100 * ((points[shown].Value - prev) / prev)
					if !finite(change) {
						panic("dashboard: Users change overflows")
					}
					deltaChip(fmt.Sprintf("%+.1f%%", change))
				}
			})
		})
	})
	return root
}
