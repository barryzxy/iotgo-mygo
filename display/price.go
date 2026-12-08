package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Price shows a current price and an old struck price.
func Price(current, old func() float64, currency string) ui.Element {
	c := ui.Current()
	if currency == "" {
		panic("display: Price needs currency")
	}
	ui.Effect(func() {
		cur, was := current(), old()
		if !finite(cur) || !finite(was) || cur < 0 || was < cur {
			panic("display: Price needs nonnegative values and an old price")
		}
	})
	t := ui.Untrack(c.Theme)
	locale := formatLocale()
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		kit.Numeric(func() string { return currency + " " + formatMoneyLocale(locale, current()) }).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)))
		if old() > current() {
			kit.Muted(func() string { return currency + " " + formatMoneyLocale(locale, old()) }).Style(s.Strikethrough(true))
		}
	})
}
