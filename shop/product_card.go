package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProductCardOptions word the card.
type ProductCardOptions struct {
	Add, Added, SoldOut string
	// Sale words the badge, "%d" taking the percent off.
	Sale string
}

// ProductCard shows image, price, rating and add; cue Pop.
func ProductCard(p Product, currency string, added *bool, o ProductCardOptions) (root, add ui.Element) {
	c := ui.Current()
	validProduct("ProductCard", p)
	if p.Image == nil || added == nil {
		panic(fmt.Sprintf("shop: ProductCard %q needs an image and bound state", p.Name))
	}
	def(&o.Add, "Add to cart")
	def(&o.Added, "Added")
	def(&o.SoldOut, "Sold out")
	def(&o.Sale, "-%d%%")
	t := c.Theme()
	root = kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(p.Name))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	zoom := root.AnimateTo("zoom", unit(root.Hovered()), ui.Smooth)
	root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Image(p.Image).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.AspectRatio(4.0/3)).Scale(1+0.06*zoom, 1+0.06*zoom)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if off := percentOff(p.Price, p.OldPrice); p.OldPrice > p.Price && off > 0 {
				// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Start), s.JustifySelf(s.Start), s.Margin(t.Space(2))).Children(func() {
					SaleBadge(off, SaleBadgeOptions{Format: o.Sale})
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(3))).Children(func() {
			if p.Brand != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(p.Brand).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(p.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
			if p.Reviews > 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					stars(p.Rating, t.Space(3))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("(" + strconv.Itoa(p.Reviews) + ")").Style(s.FontSize(t.Rem(0.7)))
				})
			}
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.End)).Children(func() {
				money(p.Price, currency).Style(s.FontWeight(s.Bold))
				if p.OldPrice > p.Price {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(p.OldPrice, currency).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
				}
			})
			name, glyph := o.Add, "shopping-bag"
			switch {
			case p.Stock == 0:
				name, glyph = o.SoldOut, "ban"
			case *added:
				name, glyph = o.Added, "check"
			}
			// Keyed: optional rows above must not move its focus.
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("add")
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			add = kit.Press(ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))).Disabled(p.Stock == 0)
			ink := t.Accent.Mix(t.AccentHover, unit(add.Hovered())).Mix(t.Success, unit(*added))
			add.Background(add.AnimateColor("bg", ink, ui.Snappy)).TextColor(s.Palette.AccentText).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must(glyph)).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).ContentTransition(ui.ContentTransition{})
					ui.Text(name).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
	if add.Clicked() && p.Stock > 0 && !*added {
		*added = true
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("ProductCard", "added")
	}
	return root, add
}

// percentOff is the whole percent saved, rounded down.
func percentOff(price, old float64) int {
	if old <= price {
		return 0
	}
	return min(100, int(math.Floor((old-price)/old*100+1e-9)))
}
