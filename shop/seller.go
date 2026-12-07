package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var b ui.Element
	// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Row is an attribute now: put s.Row(…) in the element's Style, given a signal or a function of the state
	root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Children(func() {
		display.Avatar(name, o.Image).Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.NoShrink(true))
		// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
				if o.Verified {
					ui.Icon(icon.Must("badge-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				stars(rating, t.Space(3))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf("%.1f", rating)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			if o.Meta != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.Wrap(true))
			}
		})
		name, glyph := o.Follow, "user-plus"
		if *followed {
			name, glyph = o.Following, "user-check"
		}
		b = kit.Press(ui.ButtonBase().Label(name).Style(s.Radius(999), s.NoShrink(true)).Checked(*followed))
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Accent.Mix(t.AccentHover, unit(b.Hovered())).Mix(t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), unit(*followed))
		}, ui.Snappy).Get))
		b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.Border, unit(*followed)) }, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.AccentText.Mix(t.Text, unit(*followed)) }, ui.Snappy).Get))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3))).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	b.OnClick(func() {
		*followed = !*followed
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Seller", "followed", "value", *followed)
	})
	return root
}
