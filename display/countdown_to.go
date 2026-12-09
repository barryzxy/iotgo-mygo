package display

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CountdownTo is days, hours, minutes and seconds to a time.
func CountdownTo(target time.Time) ui.Element {
	c := ui.Current()
	// 计时器自己维护的状态：初拍就在装配期跑一次，写上走 OwnedWrite 报备。
	shown := ui.NewSignal("").OwnedWrite()
	var cancel func()
	var tick func()
	tick = func() {
		d := target.Sub(c.Now())
		if d < 0 {
			d = 0
		}
		days := d / (24 * time.Hour)
		d -= days * 24 * time.Hour
		hours := d / time.Hour
		d -= hours * time.Hour
		minutes := d / time.Minute
		d -= minutes * time.Minute
		seconds := d / time.Second
		shown.Set(fmt.Sprintf("%dd %02dh %02dm %02ds", days, hours, minutes, seconds))
		wait := d % time.Second
		if wait == 0 {
			wait = time.Second
		} else {
			wait += time.Millisecond
		}
		cancel = c.After(wait, tick)
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return kit.Numeric(shown).Style(s.FontFeatures("tnum"))
}
