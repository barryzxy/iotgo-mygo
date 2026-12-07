package dashboard

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QueueOptions word the card.
type QueueOptions struct{ Title, Waiting, Running string }

// Queue shows jobs waiting and running over one split bar.
func Queue(waiting, running int, o QueueOptions) ui.Element {
	c := ui.Current()
	if waiting < 0 || running < 0 || waiting > math.MaxInt-running {
		panic("dashboard: Queue needs counts of zero or more that sum without overflow")
	}
	def(&o.Title, "Job queue")
	def(&o.Waiting, "Waiting")
	def(&o.Running, "Running")
	total := waiting + running
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("list-ordered", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			row.Children(func() {
				for i, stat := range []struct {
					name, glyph string
					value       int
					ink         s.Color
				}{{o.Waiting, "hourglass", waiting, s.Palette.Warning}, {o.Running, "play", running, s.Palette.Accent}} {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					box := ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
						Surface))
					kit.Stagger(row, box, i).Children(func() {
						tile(stat.glyph, stat.ink)
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(stat.name).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(number(stat.value)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)), s.Width(s.Fill), s.SingleLine(true)).
								ContentTransition(ui.ContentTransition{Numeric: true})
						})
					})
				}
			})
			// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(2)))
			share := float32(0)
			if total > 0 {
				share = float32(float64(running) / float64(total))
			}
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			w := bar.AnimateTo("running", share, ui.Smooth)
			rest := s.Palette.SurfaceHover
			if total > 0 {
				rest = s.Palette.Warning.Alpha(0.35)
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, rest, 999)
				if w > 0 {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, s.Palette.Accent, 999)
				}
			}))
		})
	})
	return root
}
