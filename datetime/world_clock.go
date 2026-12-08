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
	t := ui.Untrack(c.Theme)
	// 各地时间一分钟一跳，指针由信号带走；本地时区只问一次。
	at := ticking(c.Now(), time.Minute)
	_, here := c.Now().Zone()
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	loc := locale()
	root.Children(func() {
		for i, z := range zones {
			// 太阳月亮与偏移都随时间走，所以都在闭包里算。
			offset := func() string {
				_, there := at.Get().In(z.Location).Zone()
				hours := strconv.FormatFloat(float64(there-here)/3600, 'f', -1, 64)
				switch {
				case there > here:
					return fmt.Sprintf(o.Ahead, hours)
				case there < here:
					return fmt.Sprintf(o.Behind, hours[1:])
				}
				return o.Same
			}
			day := func() bool {
				h := at.Get().In(z.Location).Hour()
				return h >= 6 && h < 18
			}
			row := ui.Row().Key(z.Name).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0))
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Show(day, func() {
					ui.Icon(icon.Must("sun")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
				}, func() {
					ui.Icon(icon.Must("moon")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
				})
				ui.Column().Style(s.Grow(1)).Children(func() {
					ui.Text(z.Name).Style(s.FontWeight(500))
					kit.Muted(offset)
				})
				kit.Numeric(func() string {
					return i18n.FormatDate(loc, at.Get().In(z.Location), i18n.DateOptions{Skeleton: "jm"})
				}).Style(s.FontWeight(600))
			})
		}
	})
	return root
}
