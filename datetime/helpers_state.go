package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// look is how one day cell shows; each answer is read as the cell paints,
// as choosing a day changes it without the view being made again.
type look struct{ chosen, band, dot func() bool }

// hostState mirrors a host *T the component and the app both write: our pick
// lands in the pointer, and a value the app sets from outside reaches the view
// on the next tick. 1.0 的视图只装配一轮，宿主从外面写的值没有别的路可走。
// same is nil for types == compares well enough.
func hostState[T comparable](p *T, same func(a, b T) bool) *ui.Signal[T] {
	if p == nil {
		panic("datetime: nil state")
	}
	if same == nil {
		same = func(a, b T) bool { return a == b }
	}
	sig := ui.NewSignal(*p)
	last, alive := *p, true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(sig.Get, func(v, _ T) { *p, last = v, v })
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := *p; !same(v, last) && !same(v, sig.Peek()) {
			sig.Set(v)
		}
	})
	return sig
}

// dateState mirrors a host *time.Time in a signal, comparing instants rather
// than struct bytes, so the same moment in another zone is not a change.
func dateState(p *time.Time) *ui.Signal[time.Time] {
	return hostState(p, func(a, b time.Time) bool { return a.Equal(b) })
}

// indexState mirrors a host *int, as an agenda's pick of an event.
func indexState(p *int) *ui.Signal[int] { return hostState[int](p, nil) }

// ticking keeps a clock walking: it starts at the instant given and steps by
// every, aligned to the next boundary, so a binding follows the window's clock
// the way a per-frame c.Now() did. 1.0 的视图只装配一轮，指针只能靠信号往前走；
// 计时链在组件离场时撤掉，静止的窗口不会为了它每秒醒来。
func ticking(at time.Time, every time.Duration) *ui.Signal[time.Time] {
	c := ui.Current()
	sig := ui.NewSignal(at)
	offset := at.Sub(c.Now())
	var cancel func()
	var wait func(time.Duration)
	wait = func(d time.Duration) {
		cancel = c.After(d, func() {
			sig.Set(c.Now().Add(offset))
			wait(every)
		})
	}
	// 先等到下一个整步边界，秒针才不会从半格里起步。
	wait(every - time.Duration(at.UnixNano()%int64(every)))
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return sig
}

// waking keeps a signal at the window's clock, waking when next says the
// reading changes: a day's progress at its next hundredth, a badge at the next
// midnight. next returns zero once nothing is left to wait for, and the chain
// stops there rather than waking a finished component. 组件离场时同样的链撤掉。
func waking(next func(now time.Time) time.Duration) *ui.Signal[time.Time] {
	c := ui.Current()
	sig := ui.NewSignal(c.Now())
	var cancel func()
	var wake func()
	wake = func() {
		now := c.Now()
		d := next(now)
		if d <= 0 {
			return
		}
		cancel = c.After(max(d, time.Millisecond), func() {
			sig.Set(c.Now())
			wake()
		})
	}
	wake()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return sig
}
