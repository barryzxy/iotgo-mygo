package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stat is a muted label over a rolling value.
func Stat(label string, value func() float64) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	locale := formatLocale()
	return ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5))).Children(func() {
		kit.Muted(label).Style(s.FontSize(t.Rem(0.85)))
		kit.Numeric(func() string { return formatNumberLocale(locale, value()) }).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)))
	})
}
