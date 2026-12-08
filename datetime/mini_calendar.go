package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniCalendarOptions tune a MiniCalendar.
type MiniCalendarOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// MiniCalendar is a compact month; marked days carry a dot.
func MiniCalendar(date *time.Time, marks []time.Time, o MiniCalendarOptions) ui.Element {
	c := ui.Current()
	if date == nil {
		panic("datetime: MiniCalendar needs a date")
	}
	def(&o.Previous, "Previous month")
	def(&o.Next, "Next month")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(1)), s.AlignSelf(s.Start))
	// 与 Calendar 同一套：held 跟宿主走，cursor 记着看哪个月，marks 是静态入参。
	held := dateState(date)
	cursor := ui.NewSignalFunc(*date, func(a, b time.Time) bool { return a.Equal(b) })
	root.Children(func() {
		back, ahead := head(func() string {
			return i18n.FormatDate(locale(), monthOf(cursor.Get()), i18n.DateOptions{Skeleton: "yMMM"})
		}, o.Previous, o.Next)
		kit.Click(back, sound.Tap, func() { cursor.Set(addMonths(cursor.Peek(), -1)) })
		kit.Click(ahead, sound.Tap, func() { cursor.Set(addMonths(cursor.Peek(), 1)) })
		// 月份交给格子的信号：换月只换日子，格子不重建，焦点不丢。
		grid(func() time.Time { return monthOf(cursor.Get()) }, cursor.Get, true, ui.NewSignal(time.Time{}),
			func(d time.Time) look {
				marked := false
				for _, k := range marks {
					marked = marked || sameDay(d, k)
				}
				return look{
					chosen: func() bool { return sameDay(d, held.Get()) },
					dot:    func() bool { return marked },
				}
			}, func(day time.Time) {
				held.Set(onDay(day, held.Peek()))
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("MiniCalendar", "picked", "day", day.Day())
			}, func(d time.Time) { cursor.Set(d) })
	})
	return root
}
