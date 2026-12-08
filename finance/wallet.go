package finance

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	t := ui.Untrack(c.Theme)
	// 刚发出的是哪一枚由宿主记着：镜成信号，每行自己问「是我吗」，发出的徽章就换行。
	chosen := ptrInt(sent)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("wallet", o.Title, func() {
			money(total, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, coin := range coins {
				var send ui.Element
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(coins)-1))), s.BorderWidth(0, 0, 1, 0)).Key(coin.Symbol)

				kit.Stagger(list, row, i).Children(func() {
					symbolTile(coin.Symbol)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(coin.Symbol).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
						if coin.Name != "" {
							kit.Muted(coin.Name).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						}
					})
					ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(t.Space(0.5))).Children(func() {
						money(coin.Value, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
						kit.Numeric(strconv.FormatFloat(coin.Amount, 'f', -1, 64)+" "+coin.Symbol).
							Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					})
					ui.Show(func() bool { return chosen.Get() == i }, func() {
						kit.Arrive(kit.Chip(o.Sent, s.Palette.Success), s.Transform{Scale: 0.8}, 0).Key("sent")
					})
					send = kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.SendFor, coin.Symbol)).Tooltip(o.Send).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Key("send")
					hot := kit.Hover(send)
					send.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.Accent.Alpha(0.12 * unit(hot.Get()))
					}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
						return t.Text.Mix(t.Accent, unit(hot.Get()))
					}, ui.Snappy).Get))
					send.Children(func() {
						ui.Icon(icon.Must("send")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					})
				})
				send.OnClick(func() {
					chosen.Set(i)
					sound.Play(sound.Send)
					kit.Log("Wallet", "sent", "index", i)
				})
			}
		})
	})
	return root
}
