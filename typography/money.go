package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Money shows a currency code and two decimals.
//
// 同 Number：收 ui.FloatValue，金额跟着信号走，格式化放在取值函数里。币种是调用方
// 定的标签，不随行情变，仍收字面量。
func Money[V ui.FloatValue](amount V, currency string) ui.Element {
	read := kit.ReadNum(amount)
	if !finiteNumber(once(amount, read)) || currency == "" {
		panic("typography: Money needs a finite amount and currency")
	}
	locale := formatLocale()
	return kit.Numeric(func() string {
		text := i18n.FormatNumber(locale, read(), i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2})
		return currency + " " + text
	})
}
