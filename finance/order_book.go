package finance

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BookLevel is one order book price and amount.
type BookLevel struct {
	Price, Amount float64
}

// OrderBookOptions word the book; Spread takes the gap.
type OrderBookOptions struct{ Title, Bids, Asks, Price, Amount, Spread string }

// sides validates a book and sorts each side descending.
func sides(component string, bids, asks []BookLevel) ([]BookLevel, []BookLevel) {
	if len(bids) == 0 || len(asks) == 0 {
		panic(fmt.Sprintf("finance: %s needs bids and asks", component))
	}
	for _, l := range slices.Concat(bids, asks) {
		if l.Price <= 0 || l.Amount <= 0 || !finite(l.Price) || !finite(l.Amount) {
			panic(fmt.Sprintf("finance: %s level at %v needs a positive price and amount", component, l.Price))
		}
	}
	down := func(a, b BookLevel) int { return cmp.Compare(b.Price, a.Price) }
	bids, asks = slices.SortedFunc(slices.Values(bids), down), slices.SortedFunc(slices.Values(asks), down)
	if bids[0].Price >= asks[len(asks)-1].Price {
		panic(fmt.Sprintf("finance: %s is crossed: best bid %v meets best ask %v", component, bids[0].Price, asks[len(asks)-1].Price))
	}
	return bids, asks
}

// OrderBook shows asks over bids with depth; changed rows flash.
func OrderBook(bids, asks []BookLevel, currency string, o OrderBookOptions) ui.Element {
	c := ui.Current()
	if currency == "" {
		panic("finance: OrderBook needs a currency")
	}
	bids, asks = sides("OrderBook", bids, asks)
	def(&o.Title, "Order book")
	def(&o.Bids, "Bids")
	def(&o.Asks, "Asks")
	def(&o.Price, "Price")
	def(&o.Amount, "Amount")
	def(&o.Spread, "Spread %s")
	peak := 0.0
	for _, l := range slices.Concat(bids, asks) {
		peak = max(peak, l.Amount)
	}
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	level := func(list ui.Element, i int, key string, l BookLevel, ink s.Color) {
		row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1), t.Space(3))).Key(key)
		kit.Stagger(list, row, i)
		was := ui.NewSignal(l)
		until := ui.NewSignal(time.Time{})
		if *was != l {
			*was = l
			*until = c.Now().Add(400 * time.Millisecond)
		}
		flash := c.Now().Before(*until)
		if flash {
			c.After(until.Sub(c.Now()))
		}
		row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.22 * unit(flash)) }, ui.Snappy).Get))
		depth := row.AnimateTo("depth", float32(l.Amount/peak), ui.Smooth)
		row.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := r.W * depth
			p.Fill(ui.Rect{X: r.X + r.W - w, Y: r.Y, W: w, H: r.H}, ink.Alpha(0.12), 0)
		}))
		row.Children(func() {
			money(l.Price, currency).Style(s.FontSize(t.Rem(0.8)), s.TextColor(ink), s.Grow(1), s.MinWidth(0))
			kit.Numeric(strconv.FormatFloat(l.Amount, 'f', -1, 64)).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
		})
	}
	root.Children(func() {
		kit.CardHead("chart-no-axes-column", o.Title, func() {
			kit.Chip(o.Bids, s.Palette.Success)
			kit.Chip(o.Asks, s.Palette.Danger)
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3), t.Space(1), t.Space(3))).Children(func() {
			kit.Muted(o.Price).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Grow(1))
			kit.Muted(o.Amount).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		for i, l := range asks {
			level(root, i, fmt.Sprintf("ask %d", i), l, s.Palette.Danger)
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.Background(s.Palette.
			Surface), s.BorderWidth(1, 0, 1, 0)).Children(func() {
			money(bids[0].Price/2+asks[len(asks)-1].Price/2, currency).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			kit.Muted(fmt.Sprintf(o.Spread, moneyText(asks[len(asks)-1].Price-bids[0].Price, currency))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
		})
		for i, l := range bids {
			level(root, len(asks)+1+i, fmt.Sprintf("bid %d", i), l, s.Palette.Success)
		}
		ui.Box().Style(s.Height(t.Space(1)))
	})
	return root
}
