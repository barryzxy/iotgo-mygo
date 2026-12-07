package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Percent is localized percent text with sign coloring.
func Percent(value float64) ui.Element {
	if !finiteNumber(value) {
		panic("typography: Percent value must be finite")
	}

	color := s.Palette.Text
	if value > 0 {
		color = s.Palette.Success
	} else if value < 0 {
		color = s.Palette.Danger
	}
	text := i18n.FormatNumber(formatLocale(), value, i18n.NumberOptions{Percent: true})
	return kit.Numeric(text).Style(s.TextColor(color))
}
