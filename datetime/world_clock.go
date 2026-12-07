package datetime

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Zone is a named place and its location.
type Zone struct {
	Name     string
	Location *time.Location
}

// WorldClockOptions tune a WorldClock.
type WorldClockOptions struct {
	// Same, Ahead and Behind describe offsets; two take hours.
	Same, Ahead, Behind string
}

// WorldClock lists zones with their local times and offsets.
func WorldClock(zones []Zone, o WorldClockOptions) ui.Element {
	c := ui.Current()
	if len(zones) == 0 {
		panic("datetime: WorldClock needs zones")
	}
	for _, z := range zones {
		if z.Name == "" || z.Location == nil {
			panic(fmt.Sprintf("datetime: WorldClock zone %q needs a name and a location", z.Name))
		}
	}
	def(&o.Same, "Same time")
	def(&o.Ahead, "%s h ahead")
	def(&o.Behind, "%s h behind")
	t := c.Theme()
	now := c.Now()
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(time.Minute - time.Duration(now.Second())*time.Second - time.Duration(now.Nanosecond()))
	_, here := now.Zone()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		for i, z := range zones {
			at := now.In(z.Location)
			_, there := at.Zone()
			hours := strconv.FormatFloat(float64(there-here)/3600, 'f', -1, 64)
			offset := o.Same
			if there > here {
				offset = fmt.Sprintf(o.Ahead, hours)
			} else if there < here {
				offset = fmt.Sprintf(o.Behind, hours[1:])
			}
			sky := "moon"
			if at.Hour() >= 6 && at.Hour() < 18 {
				sky = "sun"
			}
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Key(z.Name).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Icon(icon.Must(sky)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
				ui.Column().Style(s.Grow(1)).Children(func() {
					ui.Text(z.Name).Style(s.FontWeight(500))
					kit.Muted(offset)
				})
				kit.Numeric(i18n.FormatDate(locale(), at, i18n.DateOptions{Skeleton: "jm"})).Style(s.FontWeight(600))
			})
		}
	})
}
