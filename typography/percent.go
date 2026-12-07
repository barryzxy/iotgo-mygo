package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Percent is localized percent text with sign coloring.
//
// 同 Number：收 ui.FloatValue。涨跌色过去是「视图重跑时顺手算出来的」，1.0 视图不
// 重跑，所以它也得做成绑定——否则数字滚到新档位，颜色还停在第一次那一档。
func Percent[V ui.FloatValue](value V) ui.Element {
	read := kit.ReadNum(value)
	if !finiteNumber(once(value, read)) {
		panic("typography: Percent value must be finite")
	}
	locale := formatLocale()
	return kit.Numeric(func() string {
		return i18n.FormatNumber(locale, read(), i18n.NumberOptions{Percent: true})
	}).Style(s.TextColor(func() s.Color {
		switch v := read(); {
		case v > 0:
			return s.Palette.Success
		case v < 0:
			return s.Palette.Danger
		default:
			return s.Palette.Text
		}
	}))
}
