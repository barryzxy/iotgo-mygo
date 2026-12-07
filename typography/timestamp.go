package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Timestamp is localized date and time with a full tooltip.
//
// 同 Number，走 kit.TimeValue：1.0 的视图只装配一轮，把 when 拍成一次性的字符串，
// 时间戳就定格在建件那一刻。格式化与 tooltip 都走取值函数，两者跟着同一个信号变。
func Timestamp[V kit.TimeValue](when V) ui.Element {
	read := kit.ReadTime(when)
	locale := formatLocale()
	return ui.Text(func() string {
		return i18n.FormatDate(locale, read(), i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle})
	}).Tooltip(func() string {
		return i18n.FormatDate(locale, read(), i18n.DateOptions{Date: i18n.FullStyle, Time: i18n.LongStyle})
	}).ContentTransition(ui.ContentTransition{})
}
