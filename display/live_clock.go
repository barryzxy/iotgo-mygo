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
	locale := c.Region().FormatLocale(c.Locale())
	text := i18n.FormatDate(locale, c.Now(), i18n.DateOptions{Time: i18n.MediumStyle})
	next := time.Second - time.Duration(c.Now().Nanosecond())
	if next <= 0 {
		next = time.Second
	}
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(next)
	return kit.Numeric(text).Style(s.FontFeatures("tnum"))
}
