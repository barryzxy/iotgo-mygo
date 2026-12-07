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
	root := kit.Card().FillWidth().Gap(t.Space(3)).Padding(t.Space(3)).Role(ui.RoleGroup).Label(symbol)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	previous := ui.Local(root, "price", func() float64 { return price })
	until := ui.Local(root, "until", func() time.Time { return time.Time{} })
	up := ui.Local(root, "up", func() bool { return true })
	if price != *previous {
		*up = price > *previous
		*previous = price
		*until = c.Now().Add(300 * time.Millisecond)
	}
	flash := c.Now().Before(*until)
	if flash {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		c.After(until.Sub(c.Now()))
	}
	ink := s.Palette.Danger
	if *up {
		ink = s.Palette.Success
	}
	root.Background(root.AnimateColor("flash", t.Background.Mix(ink.Alpha(0.16), unit(flash)), ui.Snappy))
	root.Row().AlignItems(s.Center).Children(func() {
		symbolTile(symbol)
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(symbol).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
			if o.Name != "" {
				kit.Muted(o.Name).FontSize(t.Rem(0.75)).FillWidth().SingleLine()
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			money(price, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1))).ContentTransition(ui.ContentTransition{Numeric: true})
			changePill(change)
		})
	})
	return root
}
