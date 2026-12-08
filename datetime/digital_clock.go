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
	t := c.Theme()
	now := c.Now().In(o.Location)
	c.After(time.Second - time.Duration(now.Nanosecond()))
	skeleton := "jm"
	if o.Seconds {
		skeleton = "jms"
	}
	label := i18n.FormatDate(locale(), now, i18n.DateOptions{Skeleton: skeleton})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.FontSize(t.Rem(2)), s.FontWeight(600)).
		Role(ui.RoleText).Label(label)
	lit := unit(c.Preferences().ReduceMotion || now.Second()%2 == 0)
	return root.Children(func() {
		hour := now.Hour()
		h12 := twelve()
		if h12 {
			hour = (hour+11)%12 + 1
		}
		kit.Numeric(fmt.Sprintf("%02d", hour))
		colon := ui.Text(":")
		colon.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return lit }, ui.Smooth).Get()))
		kit.Numeric(fmt.Sprintf("%02d", now.Minute()))
		if o.Seconds {
			ui.Text(":")
			kit.Numeric(fmt.Sprintf("%02d", now.Second()))
		}
		if h12 {
			am, pm := i18n.DayPeriods(locale(), i18n.Abbreviated)
			period := am
			if now.Hour() >= 12 {
				period = pm
			}
			ui.Text(period).Style(s.FontSize(t.Rem(1)), s.TextColor(s.Palette.TextMuted), s.Margin(0, 0, 0, t.Space(2)))
		}
	})
}
