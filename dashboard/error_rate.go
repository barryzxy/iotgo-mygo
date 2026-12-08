package dashboard

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorRateOptions word the card; History holds recent rates, oldest first.
type ErrorRateOptions struct {
	Title, Rate, Limit, Over, Within string
	History                          []float64
}

// ErrorRate shows errors per minute against a limit line.
func ErrorRate(rate, limit float64, o ErrorRateOptions) ui.Element {
	c := ui.Current()
	if rate < 0 || limit <= 0 || !finite(rate) || !finite(limit) || len(o.History) > 60 {
		panic("dashboard: ErrorRate needs a rate of zero or more, a positive limit and at most 60 history points")
	}
	peak := max(rate, limit)
	for _, h := range o.History {
		if h < 0 || !finite(h) {
			panic("dashboard: ErrorRate history must be finite and not negative")
		}
		peak = max(peak, h)
	}
	def(&o.Title, "Error rate")
	def(&o.Rate, "errors per minute")
	def(&o.Limit, "Limit %.0f")
	def(&o.Over, "Over limit")
	def(&o.Within, "Within limit")
	over := rate > limit
	t := c.Theme()
	ink := s.Palette.Success
	if over {
		ink = s.Palette.Danger
	}
	history := o.History
	if len(history) == 0 {
		history = []float64{rate}
	}
	root := card()
	root.Children(func() {
		kit.CardHead("bug", o.Title, func() {
			if over {
				kit.Chip(o.Over, s.Palette.Danger)
			} else {
				kit.Chip(o.Within, s.Palette.Success)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf("%.1f", rate)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.TextColor(ink), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Rate).Style(s.FontSize(t.Rem(0.8)), s.Padding(0, 0, t.Space(1), 0), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Limit, limit)).Style(s.FontSize(t.Rem(0.75)), s.Padding(0, 0, t.Space(1), 0), s.NoShrink(true))
			})
			// TODO(mygo 1.0): .Height(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chart := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(20)))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := chart.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			hs := make([]float32, len(history))
			for i, h := range history {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				hs[i] = chart.AnimateTo(fmt.Sprint("h", i), float32(h/peak), ui.Smooth)
			}
			chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				slot := r.W / float32(len(hs))
				for i, h := range hs {
					bh := max(t.Space(0.5), r.H*h*grow)
					bar := s.Palette.Accent.Alpha(0.5)
					if history[i] > limit {
						bar = s.Palette.Danger
					}
					p.Fill(ui.Rect{X: r.X + slot*float32(i) + slot*0.15, Y: r.Y + r.H - bh, W: slot * 0.7, H: bh}, bar, t.Space(0.5))
				}
				y := r.Y + r.H - (r.H-1)*float32(limit/peak)
				dash := t.Space(1.5)
				for x := r.X; x < r.X+r.W; x += 2 * dash {
					p.Fill(ui.Rect{X: x, Y: y - 0.5, W: min(dash, r.X+r.W-x), H: 1}, s.Palette.Text, 0)
				}
			}))
		})
	})
	return root
}
