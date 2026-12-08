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
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("list-ordered", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			row.Children(func() {
				for i, stat := range []struct {
					name, glyph string
					value       int
					ink         s.Color
				}{{o.Waiting, "hourglass", waiting, s.Palette.Warning}, {o.Running, "play", running, s.Palette.Accent}} {
					box := ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
						Surface)).Key(i)
					kit.Stagger(row, box, i).Children(func() {
						tile(stat.glyph, stat.ink)
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							kit.Muted(stat.name).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
							kit.Numeric(number(stat.value)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)), s.Width(s.Fill), s.SingleLine(true)).
								ContentTransition(ui.ContentTransition{Numeric: true})
						})
					})
				}
			})
			bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(2)))
			share := float32(0)
			if total > 0 {
				share = float32(float64(running) / float64(total))
			}
			// 已完成比例是补间：建一次，Draw 里取当前值才会补齐这段动画。
			w := ui.AnimateTo(func() float32 { return share }, ui.Smooth)
			rest := s.Palette.SurfaceHover
			if total > 0 {
				rest = s.Palette.Warning.Alpha(0.35)
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, rest, 999)
				if now := w.Get(); now > 0 {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*now), H: r.H}, s.Palette.Accent, 999)
				}
			}))
		})
	})
	return root
}
