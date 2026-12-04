// Package date 提供自研的日历与日期/时间族控件，全部建在原生 MyGo 能力之上：
// 布局用 ui.Row/Column/Grid，交互用原生 Element 的 Clicked/Hovered/OverlayShortcut，
// 浮层用 ui.Popover，图标用内置 icons/lucide。不引入任何第三方 UI 库。
//
// 月份名、星期名走本包内置的中英文 Locale，不依赖宿主翻译，也不引业务文案。
// 日期算术、网格铺排、范围判断都是纯函数（见 calendar.go），在该包内单测。
package date

import "time"

// Locale 描述日历显示的星期名、月份名与一周起始日。
type Locale struct {
	// WeekdaysFull/Short 以 Sunday 为索引 0，与 time.Weekday 对齐。
	WeekdaysFull  [7]string
	WeekdaysShort [7]string
	// MonthsFull/Short 以 January 为索引 0，与 time.Month-1 对齐。
	MonthsFull  [12]string
	MonthsShort [12]string
	// FirstDay 是一周的第一天。
	FirstDay time.Weekday
}

// English 返回英文 locale，一周从周日开始。
func English() *Locale {
	return &Locale{
		WeekdaysFull:  [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		WeekdaysShort: [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		MonthsFull: [12]string{"January", "February", "March", "April", "May", "June",
			"July", "August", "September", "October", "November", "December"},
		MonthsShort: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun",
			"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		FirstDay: time.Sunday,
	}
}

// Chinese 返回中文 locale，一周从周一开始。
func Chinese() *Locale {
	return &Locale{
		WeekdaysFull:  [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"},
		WeekdaysShort: [7]string{"日", "一", "二", "三", "四", "五", "六"},
		MonthsFull: [12]string{"一月", "二月", "三月", "四月", "五月", "六月",
			"七月", "八月", "九月", "十月", "十一月", "十二月"},
		MonthsShort: [12]string{"1月", "2月", "3月", "4月", "5月", "6月",
			"7月", "8月", "9月", "10月", "11月", "12月"},
		FirstDay: time.Monday,
	}
}

// DefaultLocale 是调用方未指定 locale 时的回退（英文）。
func DefaultLocale() *Locale { return English() }

// orLocale 在 l 为 nil 时返回默认 locale。
func orLocale(l *Locale) *Locale {
	if l == nil {
		return DefaultLocale()
	}
	return l
}

// weekLabels 按 locale 的首日重排星期短名，供表头使用。
func (l *Locale) weekLabels() [7]string {
	var out [7]string
	for i := 0; i < 7; i++ {
		out[i] = l.WeekdaysShort[(int(l.FirstDay)+i)%7]
	}
	return out
}

// monthName 返回给定月份的显示名（全称）。
func (l *Locale) monthName(m time.Month) string {
	if int(m) < 1 || int(m) > 12 {
		return m.String()
	}
	return l.MonthsFull[int(m)-1]
}
