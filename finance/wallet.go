package finance

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Coin is one wallet asset; Name is optional.
type Coin struct {
	Symbol, Name string
	Amount       float64
	Value        float64
}

// WalletOptions word the card; SendFor names each send button.
type WalletOptions struct{ Title, Send, SendFor, Sent string }

// Wallet shows coin balances under their total; cue Send.
func Wallet(coins []Coin, currency string, sent *int, o WalletOptions) ui.Element {
	c := ui.Current()
	if len(coins) == 0 || currency == "" || sent == nil || *sent < -1 || *sent >= len(coins) {
		panic("finance: Wallet needs coins, a currency and send state")
	}
	total := 0.0
	for i, coin := range coins {
		if coin.Symbol == "" || coin.Amount < 0 || coin.Value < 0 || !finite(coin.Amount) || !finite(coin.Value) ||
			slices.IndexFunc(coins, func(x Coin) bool { return x.Symbol == coin.Symbol }) != i {
			panic(fmt.Sprintf("finance: Wallet coin %q needs a unique symbol and amounts of zero or more", coin.Symbol))
		}
		total += coin.Value
	}
	if !finite(total) {
		panic("finance: Wallet total overflows")
	}
	def(&o.Title, "Wallet")
	def(&o.Send, "Send")
	def(&o.SendFor, "Send %s")
	def(&o.Sent, "Sent")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("wallet", o.Title, func() {
			money(total, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, coin := range coins {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(coin.Symbol)
				var send ui.Element
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(i < len(coins)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(coins)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(list, row, i).Children(func() {
					symbolTile(coin.Symbol)
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(coin.Symbol).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
						if coin.Name != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(coin.Name).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						money(coin.Value, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(strconv.FormatFloat(coin.Amount, 'f', -1, 64)+" "+coin.Symbol).
							Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					})
					if *sent == i {
						c.Key("sent")
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(kit.Chip(o.Sent, s.Palette.Success), s.Transform{Scale: 0.8}, 0)
					}
					c.Key("send")
					send = kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.SendFor, coin.Symbol)).Tooltip(o.Send).
						Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
					send.Background(send.AnimateColor("bg", s.Palette.Accent.Alpha(0.12*unit(send.Hovered())), ui.Snappy)).
						TextColor(send.AnimateColor("ink", t.Text.Mix(t.Accent, unit(send.Hovered())), ui.Snappy))
					send.Children(func() { ui.Icon(icon.Must("send")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx) })
				})
				if send.Clicked() {
					*sent = i
					root.SetChanged()
					sound.Play(sound.Send)
					kit.Log("Wallet", "sent", "index", i)
				}
			}
		})
	})
	return root
}
