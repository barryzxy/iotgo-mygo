package feedback

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RetryInOptions tune a RetryIn.
type RetryInOptions struct {
	// Wait writes seconds left; "Retry in %d s".
	Wait string
	// Retry labels the enabled button; "Retry" when empty.
	Retry string
}

// RetryIn counts down whole seconds, then enables Retry.
func RetryIn(at time.Time, o RetryInOptions) ui.Element {
	c := ui.Current()
	if o.Wait == "" {
		o.Wait = "Retry in %d s"
	}
	if o.Retry == "" {
		o.Retry = "Retry"
	}
	// 计时器自己维护的状态：初拍就在装配期跑一次，写上走 OwnedWrite 报备。
	label := ui.NewSignal(o.Retry).OwnedWrite()
	waiting := ui.NewSignal(at.After(c.Now())).OwnedWrite()
	var cancel func()
	var tick func()
	tick = func() {
		left := at.Sub(c.Now())
		if left <= 0 {
			waiting.Set(false)
			label.Set(o.Retry)
			return
		}
		secs := left / time.Second
		if left%time.Second != 0 {
			secs++
		}
		waiting.Set(true)
		label.Set(fmt.Sprintf(o.Wait, secs))
		wait := time.Second - time.Duration(c.Now().UnixNano())%time.Second
		if wait <= 0 {
			wait = time.Second
		}
		cancel = c.After(wait, tick)
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	t := ui.Untrack(c.Theme)
	b := ui.ButtonBase().Label(func() string { return label.Get() }).Disabled(func() bool { return waiting.Get() }).Style(
		s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	kit.Press(b).Children(func() { kit.Numeric(label).ContentTransition(ui.ContentTransition{Numeric: true}) })
	kit.Click(b, sound.Tap, func() {
		kit.Log("RetryIn", "retry")
	})
	return b
}
