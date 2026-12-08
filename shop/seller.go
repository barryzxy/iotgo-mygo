package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SellerOptions word the card; Meta sits under the rating.
type SellerOptions struct {
	Follow, Following, Meta string
	Verified                bool
	Image                   *ui.Bitmap
}

// Seller shows avatar, rating and a follow pill; cue Toggle.
func Seller(name string, rating float64, followed *bool, o SellerOptions) ui.Element {
	c := ui.Current()
	if name == "" || !(rating >= 0 && rating <= 5) || followed == nil {
		panic(fmt.Sprintf("shop: Seller %q needs a rating in [0,5] and bound state", name))
	}
	def(&o.Follow, "Follow")
	def(&o.Following, "Following")
	t := ui.Untrack(c.Theme)
	// followed 收进信号并镜像回宿主 *bool：配色、勾字、图标都跟着它走。
	fol := ptrBool(followed)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var b ui.Element
	root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Children(func() {
		display.Avatar(name, o.Image).Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
				if o.Verified {
					ui.Icon(icon.Must("badge-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				}
			})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				stars(rating, t.Space(3))
				kit.Numeric(fmt.Sprintf("%.1f", rating)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			if o.Meta != "" {
				kit.Muted(o.Meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.Wrap(true))
			}
		})
		b = kit.Press(ui.ButtonBase().Label(o.Follow).Style(s.Radius(999), s.NoShrink(true))).Checked(fol.Get)
		hover := wireHover(b)
		// 底色/描边/字色都读 fol 与 hover 两条信号，配色经 AnimateColorTo 平滑过渡。
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Accent.Mix(t.AccentHover, unit(hover.Get())).Mix(t.Background.Mix(t.SurfaceHover, unit(hover.Get())), unit(fol.Get()))
		}, ui.Snappy).Get))
		b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.Border, unit(fol.Get())) }, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.AccentText.Mix(t.Text, unit(fol.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3))).Children(func() {
				// 关注态换图标，用 ui.Show 让两枚图标随信号进出，而非建一次定死。
				ui.Show(fol.Get, func() {
					ui.Icon(icon.Must("user-check")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
				}, func() {
					ui.Icon(icon.Must("user-plus")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
				})
				label := ui.NewMemoFunc(func() string {
					if fol.Get() {
						return o.Following
					}
					return o.Follow
				}, func(a, b string) bool { return a == b })
				ui.Text(label).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	b.OnClick(func() {
		fol.Set(!fol.Get())
		sound.Play(sound.Toggle)
		kit.Log("Seller", "followed", "value", fol.Get())
	})
	return root
}
