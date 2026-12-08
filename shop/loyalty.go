package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoyaltyOptions word the card; Next takes the points still needed.
type LoyaltyOptions struct{ Next, NextTier, Top, Points string }

// Loyalty shows points, the tier and progress to the next.
func Loyalty(points int, tier string, next int, o LoyaltyOptions) ui.Element {
	c := ui.Current()
	if points < 0 || tier == "" || next < 0 {
		panic(fmt.Sprintf("shop: Loyalty tier %q needs points and next at zero or more", tier))
	}
	def(&o.Next, "%d points to the next tier")
	def(&o.Top, "Top tier reached")
	def(&o.Points, "points")
	t := ui.Untrack(c.Theme)
	share := 1.0
	if next > 0 {
		share = float64(points) / (float64(points) + float64(next))
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			tile := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.15)), s.TextColor(s.Palette.Warning))
			// 皇冠入场轻旋：ui.Keyframes 建件即播一次，图标读 spin.Get() 随之转动。
			spin := ui.Keyframes([]ui.Keyframe{{Value: -12}, {At: 600 * time.Millisecond, Value: 0, Ease: ui.EaseOut}})
			tile.Children(func() {
				ui.Icon(icon.Must("crown")).Style(s.Width(18), s.Height(18)).Style(s.Rotate(func() float32 { return spin.Get() }))
			})
			ui.Text(tier).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.05)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Column().Style(s.NoShrink(true), s.Align(s.End)).Children(func() {
				kit.Numeric(fmt.Sprint(points)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.4))).ContentTransition(ui.ContentTransition{Numeric: true})
				kit.Muted(o.Points).Style(s.FontSize(t.Rem(0.7)))
			})
		})
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
		// 进度条铺满占比：与 dashboard.progress 同一手法，ui.AnimateTo 初值即目标，
		// Draw 每帧读 w.Get()，占比若变化能续帧跟随，静止时首帧就是满幅。
		w := ui.AnimateTo(func() float32 { return float32(share) }, ui.Smooth)
		bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if v := w.Get(); v > 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*v), H: r.H}, s.Palette.Warning, 999)
			}
		}))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			text := o.Top
			if next > 0 {
				text = fmt.Sprintf(o.Next, next)
			}
			kit.Muted(text).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
			if o.NextTier != "" && next > 0 {
				ui.Text(o.NextTier).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
			}
		})
	})
	return root
}
