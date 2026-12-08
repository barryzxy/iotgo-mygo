package finance

import (
	"fmt"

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

// Ticker shows a quote, tinted by the side it moved to.
func Ticker(symbol string, price, change float64, currency string, o TickerOptions) ui.Element {
	c := ui.Current()
	if symbol == "" || price < 0 || !finite(price) || !finite(change) || currency == "" {
		panic(fmt.Sprintf("finance: Ticker %q needs a finite price and change and a currency", symbol))
	}
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup).Label(symbol)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// 价格与涨跌是参数，装配一次就定了：1.0 的视图不重跑，报价要跳动得由调用方重挂。
	// 原来「变了闪一下」随 ui.Local 一起消失，涨跌方向仍由 change 自己说。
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
