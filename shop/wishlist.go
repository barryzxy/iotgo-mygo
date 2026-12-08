package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WishlistOptions name the heart's two states.
type WishlistOptions struct{ Save, Saved string }

// Wishlist is a product row with a heart; cue Toggle.
func Wishlist(p Product, currency string, saved *bool, o WishlistOptions) ui.Element {
	c := ui.Current()
	validProduct("Wishlist", p)
	if saved == nil || currency == "" {
		panic(fmt.Sprintf("shop: Wishlist %q needs a currency and bound state", p.Name))
	}
	def(&o.Save, "Save")
	def(&o.Saved, "Saved")
	t := ui.Untrack(c.Theme)
	// saved 收进信号并镜像回宿主 *bool：底色、字色、弹跳都跟着它走。
	savedSig := ptrBool(saved)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2))).Role(ui.RoleGroup).Label(p.Name)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var b ui.Element
	root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Children(func() {
		if p.Image != nil {
			ui.Image(p.Image).Fit(ui.Cover).Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.NoShrink(true), s.Radius(t.Radius))
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(p.Name).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
			money(p.Price, currency).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted))
		})
		name := ui.NewMemoFunc(func() string {
			if savedSig.Get() {
				return o.Saved
			}
			return o.Save
		}, func(a, b string) bool { return a == b })
		b = kit.Press(ui.ButtonBase().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Checked(savedSig.Get)).Key("heart")
		b.Label(name).Tooltip(name)
		hover := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.SurfaceHover.Alpha(unit(hover.Get())).Mix(s.Palette.Danger.Alpha(0.12), unit(savedSig.Get()))
		}, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(savedSig.Get())) }, ui.Snappy).Get))
		// 点亮的弹跳：pop 跟着 saved 从 0 弹到 1，缩放用它的过冲峰值。
		pop := ui.AnimateTo(func() float32 { return unit(savedSig.Get()) }, ui.Bouncy)
		b.Children(func() {
			heart := ui.Icon(icon.Must("heart")).Style(s.Width(18), s.Height(18))
			heart.Style(s.ScaleX(func() float32 { v := pop.Get(); return 1 + 0.3*v*(1-v)*4 }), s.ScaleY(func() float32 { v := pop.Get(); return 1 + 0.3*v*(1-v)*4 }))
		})
	})
	b.OnClick(func() {
		savedSig.Set(!savedSig.Get())
		sound.Play(sound.Toggle)
		kit.Log("Wishlist", "saved", "value", savedSig.Get())
	})
	return root
}
