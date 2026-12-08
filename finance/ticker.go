package finance

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TickerItem is one quoted symbol.
type TickerItem struct {
	Symbol string
	Price  float64
	Change float64
}

// TickerOptions add an optional company name.
type TickerOptions struct{ Name string }

// Ticker shows a quote that flashes as the price moves.
func Ticker(symbol string, price, change float64, currency string, o TickerOptions) ui.Element {
	c := ui.Current()
	if symbol == "" || price < 0 || !finite(price) || !finite(change) || currency == "" {
		panic(fmt.Sprintf("finance: Ticker %q needs a finite price and change and a currency", symbol))
	}
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup).Label(symbol)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	previous := ui.NewSignal(price)
	until := ui.NewSignal(time.Time{})
	up := ui.NewSignal(true)
	if price != *previous {
		*up = price > *previous
		*previous = price
		*until = c.Now().Add(300 * time.Millisecond)
	}
	flash := c.Now().Before(*until)
	if flash {
		c.After(until.Sub(c.Now()))
	}
	ink := s.Palette.Danger
	if *up {
		ink = s.Palette.Success
	}
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(ink.Alpha(0.16), unit(flash)) }, ui.Snappy).Get))
	root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Children(func() {
		symbolTile(symbol)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(symbol).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
			if o.Name != "" {
				kit.Muted(o.Name).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
			}
		})
		ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
			money(price, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1))).ContentTransition(ui.ContentTransition{Numeric: true})
			changePill(change)
		})
	})
	return root
}
