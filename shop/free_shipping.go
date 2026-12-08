package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FreeShippingOptions word the bar; Remaining takes the amount left.
type FreeShippingOptions struct{ Remaining, Free string }

// FreeShipping fills a bar toward free shipping, green when reached.
func FreeShipping(amount, threshold float64, currency string, o FreeShippingOptions) ui.Element {
	c := ui.Current()
	if amount < 0 || threshold <= 0 || !finite(amount) || !finite(threshold) || currency == "" {
		panic(fmt.Sprintf("shop: FreeShipping needs amounts and a positive threshold, got %v of %v", amount, threshold))
	}
	def(&o.Remaining, "%s away from free shipping")
	def(&o.Free, "Free shipping unlocked")
	t := ui.Untrack(c.Theme)
	done := amount >= threshold
	// done 由建件参数算出，整张脸只排一次：ink 直接是定色，无需再挂元素动画。
	ink := t.Accent.Mix(t.Success, unit(done))
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		tile := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
		glyph := "truck"
		if done {
			glyph = "package-check"
		}
		tile.Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(18), s.Height(18)).ContentTransition(ui.ContentTransition{})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2))).Children(func() {
			text := o.Free
			if !done {
				text = fmt.Sprintf(o.Remaining, moneyText(threshold-amount, currency))
			}
			label := ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill)).ContentTransition(ui.ContentTransition{})
			if done {
				label.Style(s.FontWeight(s.Bold)).Style(s.TextColor(ink))
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				bar := ui.Box().Style(s.Grow(1), s.Height(t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Surface))
				// 进度条从 0 长到本次的占比：建一次动画值再推进目标，Draw 每帧读它。
				share := ui.NewAnimated(0, ui.Smooth)
				share.Animate(float32(min(1.0, amount/threshold)), ui.Smooth)
				bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					frac := share.Get()
					if frac > 0 {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*frac), H: r.H}, ink, 999)
					}
				}))
				kit.Muted(moneyText(threshold, currency)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
		})
	})
	return root
}
