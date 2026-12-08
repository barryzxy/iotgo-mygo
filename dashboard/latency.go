package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LatencyOptions word the card.
type LatencyOptions struct{ Title, P50, P95, P99 string }

// Latency shows three percentiles on tiles and a scale.
func Latency(p50, p95, p99 float64, o LatencyOptions) ui.Element {
	c := ui.Current()
	if p50 < 0 || p95 < p50 || p99 < p95 || !finite(p50) || !finite(p95) || !finite(p99) {
		panic("dashboard: Latency needs finite p50 ≤ p95 ≤ p99 of zero or more")
	}
	def(&o.Title, "Latency")
	def(&o.P50, "p50")
	def(&o.P95, "p95")
	def(&o.P99, "p99")
	t := ui.Untrack(c.Theme)
	scale := p99
	if scale == 0 {
		scale = 1
	}
	rows := []struct {
		name  string
		value float64
		ink   s.Color
	}{{o.P50, p50, s.Palette.Success}, {o.P95, p95, s.Palette.Warning}, {o.P99, p99, s.Palette.Danger}}
	root := card()
	root.Children(func() {
		kit.CardHead("timer", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			tiles := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			tiles.Children(func() {
				for i, row := range rows {
					box := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(s.Palette.Surface)).Key(i)
					kit.Stagger(tiles, box, i).Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(row.ink))
							kit.Muted(row.name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
						kit.Numeric(duration(row.value)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.Width(s.Fill), s.SingleLine(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
					})
				}
			})
			track := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(5)))
			// 每个点的位置是补间：装配一次建好，Draw 里取当前值。
			xs := make([]*ui.Animated, len(rows))
			for i, row := range rows {
				target := float32(row.value / scale)
				xs[i] = ui.AnimateTo(func() float32 { return target }, ui.Smooth)
			}
			track.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				y := r.Y + r.H/2
				p.Fill(ui.Rect{X: r.X, Y: y - t.Space(0.5), W: r.W, H: t.Space(1)}, s.Palette.SurfaceHover, 999)
				p.Fill(ui.Rect{X: r.X, Y: y - t.Space(0.5), W: r.W * xs[0].Get(), H: t.Space(1)}, s.Palette.Success.Alpha(0.5), 999)
				for i, row := range rows {
					x, d := r.X+t.Space(1.5)+(r.W-t.Space(3))*xs[i].Get(), t.Space(3)
					p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Background, 999)
					p.Fill(ui.Rect{X: x - d/3, Y: y - d/3, W: 2 * d / 3, H: 2 * d / 3}, row.ink, 999)
				}
			}))
		})
	})
	return root
}

// duration writes milliseconds, switching to seconds from one second.
func duration(ms float64) string {
	if ms >= 1000 {
		return fmt.Sprintf("%.2f s", ms/1000)
	}
	return fmt.Sprintf("%.0f ms", ms)
}
