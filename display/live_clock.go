package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LiveClock is the current time with seconds ticking.
func LiveClock() ui.Element {
	c := ui.Current()
	locale := formatLocale()
	shown := ui.NewSignal("")
	var cancel func()
	var tick func()
	tick = func() {
		now := c.Now()
		shown.Set(i18n.FormatDate(locale, now, i18n.DateOptions{Time: i18n.MediumStyle}))
		next := time.Second - time.Duration(now.Nanosecond())
		if next <= 0 {
			next = time.Second
		}
		cancel = c.After(next, tick)
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return kit.Numeric(shown).Style(s.FontFeatures("tnum"))
}
