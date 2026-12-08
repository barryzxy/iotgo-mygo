package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DigitalClockOptions tune a DigitalClock.
type DigitalClockOptions struct {
	// Location is the zone shown; local time when nil.
	Location *time.Location
	// Seconds adds a seconds field.
	Seconds bool
}

// DigitalClock rolls its digits; the colon blinks each second.
func DigitalClock(o DigitalClockOptions) ui.Element {
	c := ui.Current()
	if o.Location == nil {
		o.Location = time.Local
	}
	t := ui.Untrack(c.Theme)
	// 秒与冒号每秒动一次，指针由信号带走，视图不再重跑。
	at := ticking(c.Now().In(o.Location), time.Second)
	skeleton := "jm"
	if o.Seconds {
		skeleton = "jms"
	}
	loc := locale()
	label := func() string { return i18n.FormatDate(loc, at.Get(), i18n.DateOptions{Skeleton: skeleton}) }
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.FontSize(t.Rem(2)), s.FontWeight(600)).
		Role(ui.RoleText).Label(label)
	h12 := twelve()
	// 冒号隔秒亮一次，放缓动时则一直亮着：偏好与秒数都在补间自己的目标函数里
	// 读，装配期不抄一份死值。
	lit := ui.AnimateTo(func() float32 {
		if c.Preferences().ReduceMotion || at.Get().Second()%2 == 0 {
			return 1
		}
		return 0
	}, ui.Smooth)
	hour := func() string {
		h := at.Get().Hour()
		if h12 {
			h = (h+11)%12 + 1
		}
		return fmt.Sprintf("%02d", h)
	}
	root.Children(func() {
		kit.Numeric(hour)
		colon := ui.Text(":")
		colon.Style(ui.LiveOpacity(lit))
		kit.Numeric(func() string { return fmt.Sprintf("%02d", at.Get().Minute()) })
		if o.Seconds {
			ui.Text(":")
			kit.Numeric(func() string { return fmt.Sprintf("%02d", at.Get().Second()) })
		}
		// 上下午由选项定，格子留不留是静态的；写哪个词随时刻换。
		if h12 {
			ui.Text(func() string {
				am, pm := i18n.DayPeriods(loc, i18n.Abbreviated)
				if at.Get().Hour() >= 12 {
					return pm
				}
				return am
			}).Style(s.FontSize(t.Rem(1)), s.TextColor(s.Palette.TextMuted), s.Margin(0, 0, 0, t.Space(2)))
		}
	})
	return root
}
