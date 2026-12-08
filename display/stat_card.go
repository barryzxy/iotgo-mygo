package display

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatCard pairs a rolling value with a delta.
func StatCard(label string, value func() float64, delta float64) ui.Element {
	c := ui.Current()
	if !finite(delta) {
		panic("display: StatCard delta must be finite")
	}
	t := ui.Untrack(c.Theme)
	locale := formatLocale()
	root := kit.Card().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
	return root.Children(func() {
		kit.Muted(label).Style(s.FontSize(t.Rem(0.85)))
		kit.Numeric(func() string { return formatNumberLocale(locale, value()) }).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.5)))
		color := s.Palette.TextMuted
		if delta > 0 {
			color = s.Palette.Success
		} else if delta < 0 {
			color = s.Palette.Danger
		}
		kit.Numeric(fmt.Sprintf("%+.1f%%", delta)).Style(s.TextColor(color), s.FontSize(t.Rem(0.85)))
	})
}
