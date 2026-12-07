package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Metric is a rolling value with a caller's unit.
func Metric(value func() float64, unit string) ui.Element {
	if unit == "" {
		panic("display: Metric needs a unit")
	}
	locale := formatLocale()
	return kit.Numeric(func() string { return formatNumberLocale(locale, value()) + " " + unit })
}
