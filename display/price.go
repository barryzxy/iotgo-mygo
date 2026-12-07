package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Price shows a current price and an old struck price.
func Price(current, old float64, currency string) ui.Element {
	c := ui.Current()
	if currency == "" || !finite(current) || !finite(old) || current < 0 || old < current {
		panic("display: Price needs nonnegative values and an old price")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(currency+" "+formatMoney(current)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)))
		if old > current {
			kit.Muted(currency + " " + formatMoney(old)).Style(s.Strikethrough(true))
		}
	})
}
