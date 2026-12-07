package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math/big"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartDrawerOptions word the drawer.
type CartDrawerOptions struct {
	Title, Empty, Subtotal, Checkout, Note string
}

// CartDrawer shows cart items, the subtotal and checkout; cue Open.
func CartDrawer(items []CartItem, currency string, checkout *bool, o CartDrawerOptions) (root, send ui.Element) {
	c := ui.Current()
	if checkout == nil || currency == "" {
		panic("shop: CartDrawer needs a currency and checkout state")
	}
	// Quantities may sum past int, so count wide.
	total, count := 0.0, new(big.Int)
	for _, item := range items {
		validProduct("CartDrawer", item.Product)
		if item.Quantity <= 0 || item.Quantity > item.Product.Stock {
			panic(fmt.Sprintf("shop: CartDrawer %q needs a quantity within stock", item.Product.Name))
		}
		total += item.Product.Price * float64(item.Quantity)
		count.Add(count, big.NewInt(int64(item.Quantity)))
	}
	def(&o.Title, "Your cart")
	def(&o.Empty, "Your cart is empty")
	def(&o.Subtotal, "Subtotal")
	def(&o.Checkout, "Checkout")
	def(&o.Note, "Shipping and taxes are added at checkout")
	t := c.Theme()
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleDialog).Label(o.Title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{X: t.Space(4)}, 0)
	root.Children(func() {
		kit.CardHead("shopping-bag", o.Title, func() {
			kit.Chip(count.String(), s.Palette.Accent)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2))).Children(func() {
			if len(items) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(5))).Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("shopping-bag")).Size(22, 22).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
			}
			for i, item := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1)))
				kit.Stagger(root, row, i).Children(func() {
					if item.Product.Image != nil {
						ui.Image(item.Product.Image).Fit(ui.Cover).Size(t.Space(12), t.Space(12)).Style(s.NoShrink(true), s.Radius(t.Radius))
					}
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(item.Product.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(strconv.Itoa(item.Quantity)+" ×").Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							money(item.Product.Price, currency).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
						})
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(item.Product.Price*float64(item.Quantity), currency).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(o.Subtotal).Style(s.FontWeight(s.Bold), s.Grow(1))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(total, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.05))).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.75)))
			c.Key("checkout")
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			send = kit.Press(ui.ButtonBase().Label(o.Checkout).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))).Disabled(len(items) == 0)
			send.Background(send.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(send.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Text(o.Checkout).Style(s.FontWeight(s.Bold), s.NoShrink(true))
					arrow := ui.Icon(icon.Must("arrow-right")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx)
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					arrow.Translate(arrow.AnimateTo("nudge", t.Space(1)*unit(send.Hovered()), ui.Snappy), 0)
				})
			})
		})
	})
	if send.Clicked() && len(items) > 0 {
		*checkout = true
		root.SetChanged()
		sound.Play(sound.Open)
		kit.Log("CartDrawer", "checkout", "items", len(items))
	}
	return root, send
}
