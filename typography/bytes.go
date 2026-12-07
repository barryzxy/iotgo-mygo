package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Bytes is a human byte size with rolling digits.
//
// 同 Number，但走 kit.CountValue：字节数是 int64，ui.FloatValue 的并集里没有它
// （它的 ~int 只覆盖 int），换算也别绕道 float64 去丢精度。
func Bytes[V kit.CountValue](n V) ui.Element {
	read := kit.ReadCount(n)
	if once(n, read) < 0 {
		panic("typography: Bytes count must be non-negative")
	}
	locale := formatLocale()
	return kit.Numeric(func() string {
		value, unit := float64(read()), 0
		units := [...]string{"B", "KB", "MB", "GB", "TB"}
		for value >= 1000 && unit < len(units)-1 {
			value /= 1000
			unit++
		}
		o := i18n.NumberOptions{MaxFractionDigits: 1}
		if unit == 0 {
			o.Integer = true
		}
		return i18n.FormatNumber(locale, value, o) + " " + units[unit]
	})
}
