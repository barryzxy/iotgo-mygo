package shop

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniCartOptions word the popover; Each takes quantity and price.
type MiniCartOptions struct{ Cart, Empty, Subtotal, Each, More string }

// MiniCart is a counted bag opening the cart; cue Open.
func MiniCart(items []CartItem, currency string, open *bool, o MiniCartOptions) ui.Element {
	c := ui.Current()
	if open == nil || currency == "" {
		panic("shop: MiniCart needs a currency and open state")
	}
	total, count := 0.0, new(big.Int)
	for i, item := range items {
		validProduct("MiniCart", item.Product)
		if item.Quantity <= 0 || item.Quantity > item.Product.Stock ||
			slices.IndexFunc(items, func(x CartItem) bool { return x.Product.Name == item.Product.Name }) != i {
			panic(fmt.Sprintf("shop: MiniCart %q needs a unique line with a quantity within stock", item.Product.Name))
		}
		total += item.Product.Price * float64(item.Quantity)
		count.Add(count, big.NewInt(int64(item.Quantity)))
	}
	def(&o.Cart, "Cart")
	def(&o.Empty, "Your cart is empty")
	def(&o.Subtotal, "Subtotal")
	def(&o.Each, "%d × %s")
	def(&o.More, "99+")
	badge := count.String()
	if count.Cmp(big.NewInt(99)) > 0 {
		badge = o.More
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(o.Cart).Tooltip(o.Cart).Size(t.Space(11), t.Space(11)).Style(s.Radius(999)).Expanded(*open))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Surface.Mix(t.SurfaceHover, unit(b.Hovered() || *open)), ui.Snappy))
		b.Children(func() {
			ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Icon(icon.Must("shopping-bag")).Size(18, 18).Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Center), s.JustifySelf(s.Center))
				if count.Sign() > 0 {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MinWidth(t.Space(4.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					pill := kit.Numeric(badge).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.MinWidth(t.Space(4.5)), s.TextAlign(s.Center), s.Padding(t.Space(0.25), t.Space(1)), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Start), s.JustifySelf(s.End)).ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(pill, s.Transform{Scale: 0.5}, 0)
				}
			})
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*open = !*open
			root.SetChanged()
			if *open {
				sound.Play(sound.Open)
			} else {
				sound.Play(sound.Close)
			}
			kit.Log("MiniCart", "toggled", "open", *open)
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(b, open, func(panel ui.Element) {
			panel.Margin(t.Space(1), 0, 0, 0).Width(t.Space(76)).Gap(t.Space(2)).Padding(t.Space(3)).Radius(t.Radius).
				Background(s.Palette.Background).Border(1, s.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0.5, 0)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95, Y: -t.Space(1)}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(o.Cart).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				kit.Chip(count.String(), s.Palette.Accent)
			})
			if len(items) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(4), 0), s.TextColor(s.Palette.TextMuted)).Children(func() {
					ui.Icon(icon.Must("shopping-bag")).Size(24, 24)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
				return
			}
			// TODO(mygo 1.0): .MaxHeight(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(2)))
			list.Children(func() {
				for i, item := range items {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(item.Product.Name)
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center))
					kit.Stagger(list, row, i).Children(func() {
						thumb(item.Product.Image, t.Space(10))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(item.Product.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Each, item.Quantity, moneyText(item.Product.Price, currency))).Style(s.FontSize(t.Rem(0.75)))
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						money(item.Product.Price*float64(item.Quantity), currency).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2), 0, 0, 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Text(o.Subtotal).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				money(total, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			})
		}).Dismissed() {
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("MiniCart", "dismissed")
		}
	})
	return root
}
