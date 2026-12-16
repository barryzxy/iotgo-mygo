package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// look is how one day cell shows; each answer is read as the cell paints,
// as choosing a day changes it without the view being made again.
type look struct{ chosen, band, dot func() bool }

// hostState 镜像一个宿主 *T，组件与应用都往它写：我们选中的值落进指针，应用从
// 外面设的值也在下一拍传到视图。1.0 的视图只装配一轮，宿主从外面写的值没有
// 别的路可走。same 可以为 nil，只要这个类型的 == 就比得够准。
//
// 这座桥交不进 kit.MirrorPtr：那里的判等写死了 ==，而 time.Time 要的是比时刻。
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

// waking 把一路信号挂在窗口的时钟上，只在 next 说读数要变的那一刻才醒：一天的
// 进度在下个百分之一秒，徽标在下个零点。next 一旦返回零就说明没什么可等了，
// 链就停在那里，而不是去叫醒一个已经结束的组件。组件离场时同样的链撤掉。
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
