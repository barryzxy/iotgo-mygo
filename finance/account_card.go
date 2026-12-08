package finance

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccountCardOptions word the face; Mask takes the last four digits.
type AccountCardOptions struct{ Mask, Holder, Expires, Network string }

// AccountCard is a bank card face with a masked number.
func AccountCard(bank, last4 string, o AccountCardOptions) ui.Element {
	c := ui.Current()
	if bank == "" || len(last4) != 4 {
		panic(fmt.Sprintf("finance: AccountCard %q needs four digits, got %q", bank, last4))
	}
	for _, r := range last4 {
		if r < '0' || r > '9' {
			panic(fmt.Sprintf("finance: AccountCard %q needs four digits, got %q", bank, last4))
		}
	}
	def(&o.Mask, "•••• %s")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.MaxWidth(t.Space(90)), s.MinHeight(t.Space(50)), s.Justify(s.SpaceBetween), s.Gap(t.Space(3)), s.Padding(t.Space(5)), s.Radius(t.Radius), s.Background(s.Palette.
		Accent), s.TextColor(s.Palette.
		AccentText), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.12)})).
		Role(ui.RoleGroup).Label(bank)
	kit.Arrive(root, s.Transform{Y: t.Space(3), Rotate: -2}, 0)
	// 扫光是一个独立的值：1.0 里动画不再挂在元素上，绘制时读它这一帧走到哪。
	sweep := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		ring := s.Palette.AccentText.Alpha(0.1)
		big, small := r.H*1.2, r.H*0.7
		at := sweep.Get()
		p.Fill(ui.Rect{X: r.X + r.W - big*0.6*at, Y: r.Y - big*0.5, W: big, H: big}, ring, 999)
		p.Fill(ui.Rect{X: r.X + r.W - small*0.8, Y: r.Y + r.H - small*0.5, W: small, H: small}, ring, 999)
	}))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(bank).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Network != "" {
				ui.Text(o.Network).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Italic(true), s.NoShrink(true))
			}
		})
		ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(7.5))).Style(s.Radius(t.Space(1.5)), s.Background(t.Warning.Mix(t.AccentText, 0.35)), s.BorderWidth(1), s.BorderColor(s.Palette.
			AccentText.Alpha(0.35)))
		ui.Textf(o.Mask, last4).Style(s.Font("monospace"), s.FontSize(t.Rem(1.15)), s.NoShrink(true))
		if o.Holder != "" || o.Expires != "" {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(o.Holder).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				kit.Numeric(o.Expires).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
			})
		}
	})
	return root
}
