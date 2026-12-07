package display

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatCard pairs a rolling value with a delta.
func StatCard(label string, value, delta float64) ui.Element {
	c := ui.Current()
	if !finite(delta) {
		panic("display: StatCard delta must be finite")
	}
	t := c.Theme()
	root := kit.Card().AlignSelf(s.Start).Gap(t.Space(2)).Padding(theme.InsetCard.Pad())
	return root.Children(func() {
		kit.Muted(label).FontSize(t.Rem(0.85))
		kit.Numeric(formatNumber(value)).Bold().FontSize(t.Rem(1.5))
		color := s.Palette.TextMuted
		if delta > 0 {
			color = s.Palette.Success
		} else if delta < 0 {
			color = s.Palette.Danger
		}
		kit.Numeric(fmt.Sprintf("%+.1f%%", delta)).TextColor(color).FontSize(t.Rem(0.85))
	})
}
