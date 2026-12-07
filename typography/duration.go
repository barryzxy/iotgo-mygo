package typography

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Duration is a human duration with rolling digits.
//
// 同 Number，走 kit.SpanValue：时长是 time.Duration，ui 没给它做并集约束，而进度、
// 运行时长这些恰恰是每帧都在涨的信号。
func Duration[V kit.SpanValue](d V) ui.Element {
	read := kit.ReadSpan(d)
	if once(d, read) < 0 {
		panic("typography: Duration must be non-negative")
	}
	return kit.Numeric(func() string {
		d := read()
		switch {
		case d >= time.Hour:
			return fmt.Sprintf("%dh %dm", d/time.Hour, (d%time.Hour)/time.Minute)
		case d >= time.Minute:
			return fmt.Sprintf("%dm %ds", d/time.Minute, (d%time.Minute)/time.Second)
		default:
			return fmt.Sprintf("%ds", d/time.Second)
		}
	})
}
