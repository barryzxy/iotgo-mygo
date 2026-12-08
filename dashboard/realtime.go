package dashboard

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RealtimeOptions word the card; History holds recent counts, oldest first.
type RealtimeOptions struct {
	Label, Note string
	History     []int
}

// Realtime shows a live count; digits tick, the dot pulses.
func Realtime(count int, o RealtimeOptions) ui.Element {
	c := ui.Current()
	if count < 0 || len(o.History) > 60 {
		panic("dashboard: Realtime needs a count of zero or more and at most 60 history points")
	}
	peak := max(1, count)
	for _, h := range o.History {
		if h < 0 {
			panic("dashboard: Realtime history must not be negative")
		}
		peak = max(peak, h)
	}
	def(&o.Label, "Visitors now")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			dot := ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4))).Style(s.NoShrink(true))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			beat := float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(dot.Loop("pulse", 1400*time.Millisecond, ui.Linear))))
			dot.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, s.Palette.Success.Alpha(0.25*beat), 999)
				d := r.W * 0.5
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, s.Palette.Success, 999)
			}))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(2.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(number(count)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2.4)), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			if o.Note != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			}
		})
		if len(o.History) > 0 {
			// TODO(mygo 1.0): .Height(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bars := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(12)))
			hs := make([]float32, len(o.History))
			for i, h := range o.History {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				hs[i] = bars.AnimateTo(fmt.Sprint("h", i), float32(h)/float32(peak), ui.Smooth)
			}
			bars.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				slot := r.W / float32(len(hs))
				for i, h := range hs {
					bh := max(t.Space(0.5), r.H*h)
					ink := s.Palette.Success.Alpha(0.3 + 0.7*unit(i == len(hs)-1))
					p.Fill(ui.Rect{X: r.X + slot*float32(i) + slot*0.15, Y: r.Y + r.H - bh, W: slot * 0.7, H: bh}, ink, t.Space(0.5))
				}
			}))
		}
	})
	return root
}
