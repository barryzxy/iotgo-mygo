package typography

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// formatLocale returns the viewer's regional format.
//
// 1.0 把 Region 做成随系统设置变化的 Reader，取一次它的当前值即可：这里只在建串时用到，
// 不需要让绑定盯着它。
func formatLocale() string { c := ui.Current(); return c.Region().Peek().FormatLocale(c.Locale()) }

// finiteNumber rejects NaN and infinities.
func finiteNumber(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Number is localized text with rolling digits.
//
// 1.0 的视图只装配一轮，所以「会变的数」必须自己带来源：这里收 ui.FloatValue
// （字面量、取值函数、信号、memo 都可以），老调用点传 float64 照样编译。格式化写在
// 取值函数里，数字才跟着信号滚，kit.Numeric 的数位交叉淡入也才有东西可淡。
//
// 非有限值只在建件时拒一次：绑定里 panic 会掀掉整扇窗，信号后来给了 NaN，就让它照
// i18n 的写法显示出来——看得见总比崩了强。
func Number[V ui.FloatValue](value V) ui.Element {
	read := kit.ReadNum(value)
	if !finiteNumber(once(value, read)) {
		panic("typography: Number value must be finite")
	}
	locale := formatLocale()
	return kit.Numeric(func() string {
		return i18n.FormatNumber(locale, read(), i18n.NumberOptions{})
	})
}
