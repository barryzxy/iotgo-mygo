package devtools

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// spark 是line through values scaled into r。
func spark(r ui.Rect, values []float64, lo, hi float64) *ui.Path {
	var p ui.Path
	span := hi - lo
	if span <= 0 {
		span = 1
	}
	for i, v := range values {
		x := r.X
		if len(values) > 1 {
			x += r.W * float32(i) / float32(len(values)-1)
		}
		y := r.Y + r.H - r.H*float32((v-lo)/span)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

// ring 是circle path starting at the top, clockwise。
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// countdown 是 整 秒 左, ticking 一次 秒 as it 运行 out.
func countdown(until time.Time) *ui.Signal[int64] {
	c := ui.Current()
	// 计时器自己维护的状态：Effect 的首轮在装配期就跑，写上走 OwnedWrite 报备。
	sig := ui.NewSignal(left(c.Now(), until)).OwnedWrite()
	if sig.Peek() > 0 {
		// 倒数每秒推进一格：Effect 里续一次 c.After，走到零就停，不留常驻帧循环。
		ui.Effect(func() {
			var cancel func()
			var tick func()
			tick = func() {
				now := c.Now()
				n := left(now, until)
				sig.Set(n)
				if n <= 0 {
					return
				}
				frac := time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
				if frac == 0 {
					frac = time.Second
				}
				cancel = c.After(frac+time.Millisecond, tick)
			}
			tick()
			ui.OnCleanup(func() {
				if cancel != nil {
					cancel()
				}
			})
		})
	}
	return sig
}

// 左 是 整 秒 从 now 到 until, 从不 negative.
func left(now, until time.Time) int64 {
	// Unix 秒：Sub 在 292 年之后会饱和。
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	return max(0, secs)
}

// span 格式化 秒 as its two largest units.
func span(secs int64) string {
	switch {
	case secs >= 86400:
		return fmt.Sprintf("%dd %dh", secs/86400, secs/3600%24)
	case secs >= 3600:
		return fmt.Sprintf("%dh %dm", secs/3600, secs/60%60)
	case secs >= 60:
		return fmt.Sprintf("%dm %ds", secs/60, secs%60)
	}
	return fmt.Sprintf("%ds", secs)
}

// bounds 是least and greatest of values。
func bounds(component string, values []float64) (lo, hi float64) {
	if len(values) == 0 {
		panic(fmt.Sprintf("devtools: %s needs values", component))
	}
	lo, hi = values[0], values[0]
	for _, v := range values {
		if !finite(v) {
			panic(fmt.Sprintf("devtools: %s value %v is not finite", component, v))
		}
		lo, hi = min(lo, v), max(hi, v)
	}
	if !finite(hi - lo) {
		panic(fmt.Sprintf("devtools: %s range overflows", component))
	}
	return lo, hi
}
