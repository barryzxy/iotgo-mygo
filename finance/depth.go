package finance

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DepthOptions word the chart.
type DepthOptions struct{ Title, Bids, Asks string }

// Depth charts cumulative bids and asks as meeting steps.
func Depth(bids, asks []BookLevel, currency string, o DepthOptions) ui.Element {
	c := ui.Current()
	if currency == "" {
		panic("finance: Depth needs a currency")
	}
	bids, asks = sides("Depth", bids, asks)
	// Asks ascending, so both sides walk outward.
	out := make([]BookLevel, len(asks))
	for i, l := range asks {
		out[len(asks)-1-i] = l
	}
	cum := func(levels []BookLevel) []float64 {
		sums, total := make([]float64, len(levels)), 0.0
		for i, l := range levels {
			total += l.Amount
			if !finite(total) {
				panic("finance: Depth total overflows")
			}
			sums[i] = total
		}
		return sums
	}
	bidSum, askSum := cum(bids), cum(out)
	lo, hi := bids[len(bids)-1].Price, out[len(out)-1].Price
	peak := max(bidSum[len(bidSum)-1], askSum[len(askSum)-1])
	def(&o.Title, "Market depth")
	def(&o.Bids, "Bids")
	def(&o.Asks, "Asks")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("chart-line", o.Title, func() {
			kit.Chip(o.Bids, s.Palette.Success)
			kit.Chip(o.Asks, s.Palette.Danger)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chart := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(36)))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := chart.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				x := func(price float64) float32 { return r.X + r.W*float32((price-lo)/(hi-lo)) }
				y := func(sum float64) float32 { return r.Y + r.H - r.H*0.92*float32(sum/peak)*grow }
				side := func(levels []BookLevel, sums []float64, ink s.Color, end float32) {
					var area ui.Path
					area.MoveTo(x(levels[0].Price), r.Y+r.H)
					for i, l := range levels {
						if i > 0 {
							area.LineTo(x(l.Price), y(sums[i-1]))
						}
						area.LineTo(x(l.Price), y(sums[i]))
					}
					area.LineTo(end, y(sums[len(sums)-1])).LineTo(end, r.Y+r.H).Close()
					p.FillPath(&area, ink.Alpha(0.18))
					p.StrokePath(&area, t.Space(0.4), ink)
				}
				side(bids, bidSum, s.Palette.Success, r.X)
				side(out, askSum, s.Palette.Danger, r.X+r.W)
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.Palette.Border, 0)
			}))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(moneyText(lo, currency)).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.Basis(0))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(moneyText(lo/2+hi/2, currency)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Grow(1), s.Basis(0), s.TextAlign(s.Center))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(moneyText(hi, currency)).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.Basis(0), s.TextAlign(s.End))
			})
		})
	})
	return root
}
