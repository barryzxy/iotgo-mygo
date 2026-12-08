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
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(time.Second - time.Duration(now.Nanosecond()))
	skeleton := "jm"
	if o.Seconds {
		skeleton = "jms"
	}
	label := i18n.FormatDate(locale(), now, i18n.DateOptions{Skeleton: skeleton})
	// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		colon.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return lit }, ui.Smooth).Get()))
		kit.Numeric(fmt.Sprintf("%02d", now.Minute()))
		if o.Seconds {
			ui.Text(":")
			kit.Numeric(fmt.Sprintf("%02d", now.Second()))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if h12 {
			am, pm := i18n.DayPeriods(locale(), i18n.Abbreviated)
			period := am
			if now.Hour() >= 12 {
				period = pm
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(period).Style(s.FontSize(t.Rem(1)), s.TextColor(s.Palette.TextMuted), s.Margin(0, 0, 0, t.Space(2)))
		}
	})
}
