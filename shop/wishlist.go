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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2))).Role(ui.RoleGroup).Label(p.Name)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var b ui.Element
	// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Row is an attribute now: put s.Row(…) in the element's Style, given a signal or a function of the state
	root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Children(func() {
		if p.Image != nil {
			ui.Image(p.Image).Fit(ui.Cover).Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.NoShrink(true), s.Radius(t.Radius))
		}
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(p.Name).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			money(p.Price, currency).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted))
		})
		name := o.Save
		if *saved {
			name = o.Saved
		}
		b = kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Checked(*saved)).Key("heart")
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(s.Palette.Danger.Alpha(0.12), unit(*saved))
		}, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(*saved)) }, ui.Snappy).Get))
		pop := b.AnimateTo("pop", unit(*saved), ui.Bouncy)
		b.Children(func() {
			heart := ui.Icon(icon.Must("heart")).Style(s.Width(18), s.Height(18))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			heart.Style(s.ScaleX(1+0.3*pop*(1-pop)*4), s.ScaleY(1+0.3*pop*(1-pop)*4))
		})
	})
	b.OnClick(func() {
		*saved = !*saved
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Wishlist", "saved", "value", *saved)
	})
	return root
}
