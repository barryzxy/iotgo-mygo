package typography

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// RelativeTimeOptions override the English relative-time copy.
type RelativeTimeOptions struct {
	Now, Minute, Hour, Day string
	AgoSuffix, InPrefix    string
}

// withRelativeDefaults fills the English copy the caller left out.
func withRelativeDefaults(o RelativeTimeOptions) RelativeTimeOptions {
	if o.Now == "" {
		o.Now = "now"
	}
	if o.Minute == "" {
		o.Minute = "min"
	}
	if o.Hour == "" {
		o.Hour = "hr"
	}
	if o.Day == "" {
		o.Day = "d"
	}
	if o.AgoSuffix == "" {
		o.AgoSuffix = " ago"
	}
	if o.InPrefix == "" {
		o.InPrefix = "in "
	}
	return o
}

// relativeText words how far when is from now, and says how long until that
// wording changes so the caller can wake up then.
//
// 算术与措辞都放这里：视图只装配一次，剩下的只是「到点重算」，把它拆成纯函数才能拿
// 固定的 now 测，不用驱动时钟。
func relativeText(now, when time.Time, o RelativeTimeOptions) (string, time.Duration) {
	future := when.After(now)
	d := now.Sub(when)
	if d < 0 {
		d = -d
	}
	text := o.Now
	var unit time.Duration
	switch {
	case d >= 24*time.Hour:
		unit = 24 * time.Hour
		text = fmt.Sprintf("%d %s", d/unit, o.Day)
	case d >= time.Hour:
		unit = time.Hour
		text = fmt.Sprintf("%d %s", int(d.Hours()), o.Hour)
	case d >= time.Minute:
		unit = time.Minute
		text = fmt.Sprintf("%d %s", int(d.Minutes()), o.Minute)
	}
	if d >= time.Minute {
		if future {
			text = o.InPrefix + text
		} else {
			text += o.AgoSuffix
		}
	}
	// 唤醒点取「下一个会改掉字面量的时刻」：分钟以下看整分，以上看当前单位的边界，
	// 另加 1ms 免得正好落在边界上读到还没进位的值。
	var next time.Duration
	switch {
	case d < time.Minute && future:
		next = d + time.Minute
	case d < time.Minute:
		next = time.Minute - d
	case future:
		next = d%unit + time.Millisecond
	default:
		next = unit - d%unit
	}
	return text, next
}

// RelativeTime is relative text updating with the clock.
//
// 同 Timestamp，when 走 kit.TimeValue：事件时间本身也可能被改（推迟的工期、重排的
// 班次），拍成一次性字符串就再也跟不上了。
func RelativeTime[V kit.TimeValue](when V, o RelativeTimeOptions) ui.Element {
	c := ui.Current()
	o = withRelativeDefaults(o)
	read := kit.ReadTime(when)
	text, wait := relativeText(c.Now(), read(), o)
	shown := ui.NewSignal(text)
	// 旧写法 c.After(next) 只是索要一帧，靠视图重跑算出新字；1.0 的组件体不重跑，
	// 定时器到期得自己重算并写回信号，还要把下一轮的等待重新排上，否则文案只更新一次。
	var cancel func()
	var tick func()
	tick = func() {
		v, w := relativeText(c.Now(), read(), o)
		shown.Set(v)
		cancel = c.After(w, tick)
	}
	cancel = c.After(wait, tick)
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return ui.Text(shown).ContentTransition(ui.ContentTransition{})
}
