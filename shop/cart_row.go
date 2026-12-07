package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartRowOptions word the row's controls; Each takes the unit price.
type CartRowOptions struct{ Decrease, Increase, Remove, Each string }

// CartRow edits a line's quantity or collapses out; cue Delete.
func CartRow(item *CartItem, currency string, removed *bool, o CartRowOptions) ui.Element {
	c := ui.Current()
	if item == nil || removed == nil {
		panic("shop: CartRow needs an item and state")
	}
	validProduct("CartRow", item.Product)
	if item.Product.Image == nil || item.Quantity <= 0 || item.Quantity > item.Product.Stock {
		panic(fmt.Sprintf("shop: CartRow %q needs an image and a quantity within stock", item.Product.Name))
	}
	def(&o.Decrease, "Decrease")
	def(&o.Increase, "Increase")
	def(&o.Remove, "Remove")
	def(&o.Each, "%s each")
	t := c.Theme()
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	root := kit.Card().FillWidth().Gap(t.Space(3)).Padding(t.Space(2.5)).Role(ui.RoleGroup).Label(item.Product.Name).
		Transition(ui.ElementTransition{Position: true, Exit: &ui.Motion{Collapse: true}})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Row().AlignItems(s.Center).Children(func() {
		ui.Image(item.Product.Image).Fit(ui.Cover).Size(t.Space(14), t.Space(14)).Style(s.NoShrink(true), s.Radius(t.Radius))
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			if item.Product.Brand != "" {
				kit.Muted(item.Product.Brand).FontSize(t.Rem(0.7)).Bold()
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(item.Product.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
			kit.Muted(fmt.Sprintf(o.Each, moneyText(item.Product.Price, currency))).FontSize(t.Rem(0.75))
		})
		dec, inc := stepper(item.Quantity, item.Product.Stock, o.Decrease, o.Increase)
		delta := 0
		switch {
		case dec.Clicked():
			delta = -1
		case inc.Clicked():
			delta = 1
		}
		if delta != 0 {
			item.Quantity += delta
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("CartRow", "quantity", "value", item.Quantity)
		}
		// TODO(mygo 1.0): .MinWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		money(item.Product.Price*float64(item.Quantity), currency).Style(s.FontWeight(s.Bold), s.MinWidth(t.Space(20)), s.TextAlign(s.End)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		remove := kit.Press(ui.ButtonBase().Label(o.Remove).Tooltip(o.Remove).Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
		remove.Background(remove.AnimateColor("bg", s.Palette.Danger.Alpha(0.12*unit(remove.Hovered())), ui.Snappy)).
			TextColor(remove.AnimateColor("ink", t.TextMuted.Mix(t.Danger, unit(remove.Hovered())), ui.Snappy)).
			Children(func() { ui.Icon(icon.Must("trash-2")).Size(theme.IconSizePx, theme.IconSizePx) })
		if remove.Clicked() {
			*removed = true
			root.SetChanged()
			sound.Play(sound.Delete)
			kit.Log("CartRow", "removed")
		}
	})
	return root
}
