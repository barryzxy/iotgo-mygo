package shop

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GiftCardOptions word the face; Code shows only its last four.
type GiftCardOptions struct{ Title, From, Code string }

// GiftCard is a card face: amount, message, sender, code.
func GiftCard(amount float64, currency, message string, o GiftCardOptions) ui.Element {
	c := ui.Current()
	if amount < 0 || !finite(amount) || currency == "" || message == "" {
		panic(fmt.Sprintf("shop: GiftCard needs an amount, a currency and a message, got %v", amount))
	}
	def(&o.Title, "Gift card")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.MinHeight(t.Space(50)), s.Justify(s.SpaceBetween), s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Radius(t.Radius), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.12)})).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Rotate: -3, Scale: 0.94}, 0)
	// 光泽扫过改成一次性 ui.Keyframes：旧代码挂在 root 上的按帧动画收进动画值，Draw 每帧读它的进度。
	glow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		ring := s.Palette.AccentText.Alpha(0.1)
		g := glow.Get()
		big, small := r.H*1.1, r.H*0.6
		p.Fill(ui.Rect{X: r.X + r.W - big*0.55*g, Y: r.Y - big*0.45, W: big, H: big}, ring, 999)
		p.Fill(ui.Rect{X: r.X + r.W - small*0.9, Y: r.Y + r.H - small*0.55, W: small, H: small}, ring, 999)
	}))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Icon(icon.Must("gift")).Style(s.Width(18), s.Height(18))
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
			money(amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)))
			ui.Text(message).Style(s.FontSize(t.Rem(0.9)), s.Width(s.Fill))
		})
		if o.From != "" || o.Code != "" {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(o.From).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.AccentText.Alpha(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				if n := utf8.RuneCountInString(o.Code); n > 0 {
					last := string([]rune(o.Code)[max(0, n-4):])
					kit.Numeric("•••• "+last).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				}
			})
		}
	})
	return root
}
